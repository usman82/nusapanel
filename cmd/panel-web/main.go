package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"log/slog"
	"math/big"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"webpanel/internal/auth"
	"webpanel/internal/config"
	"webpanel/internal/db"
	"webpanel/internal/driver/backupdrv"
	"webpanel/internal/driver/filedrv"
	"webpanel/internal/driver/geodrv"
	"webpanel/internal/ipc"
	"webpanel/internal/notify"
	webui "webpanel/web"
)

var (
	panelVersion      = "1.0.0"
	githubRepoPattern = regexp.MustCompile(`^[a-zA-Z0-9_.-]+/[a-zA-Z0-9_.-]+$`)
)

func main() {
	cfg := config.Load()

	store, err := db.Open(cfg.DataDir)
	if err != nil {
		slog.Error("init db failed", "err", err)
		os.Exit(1)
	}
	defer store.Close()

	geoSvc := geodrv.NewGeoIPService(cfg.DataDir)

	if len(os.Args) > 1 && os.Args[1] == "init-admin" {
		if cnt, err := store.CountUsers(); err == nil && cnt > 0 {
			fmt.Println("ALREADY_INITIALIZED")
			return
		}
		pass := generateStrongPassword(16)
		hash, err := auth.HashPassword(pass)
		if err != nil {
			slog.Error("hash password failed", "err", err)
			os.Exit(1)
		}
		if _, err := store.InitSuperAdmin("admin", "admin@localhost", hash); err != nil {
			slog.Error("init superadmin failed", "err", err)
			os.Exit(1)
		}
		fmt.Printf("CREATED admin %s\n", pass)
		return
	}

	authMgr := auth.NewManager(store)
	agentClient := ipc.NewClient(cfg.SocketPath)
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/v1/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "service": "panel-web"})
	})

	mux.HandleFunc("GET /api/v1/setup/status", func(w http.ResponseWriter, r *http.Request) {
		count, err := store.CountUsers()
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "database error", err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"needs_setup": count == 0})
	})

	mux.HandleFunc("POST /api/v1/setup/init", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Username string `json:"username"`
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		if err := decodeJSON(w, r, &req); err != nil || ipc.ValidateUsername(req.Username) != nil || len(req.Password) < 8 || req.Email == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "valid username, email, and password (min 8 chars) required"})
			return
		}
		hash, err := auth.HashPassword(req.Password)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "internal error", err)
			return
		}
		u, err := store.InitSuperAdmin(req.Username, req.Email, hash)
		if err != nil {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": "setup already completed or invalid input"})
			return
		}
		store.LogAudit(&u.ID, "setup.init", u.Username, clientIP(r))
		writeJSON(w, http.StatusCreated, map[string]any{"user": u})
	})

	mux.HandleFunc("GET /api/v1/auth/login-options", func(w http.ResponseWriter, r *http.Request) {
		sec := loadLoginSecurity(store)
		resp := map[string]any{
			"captcha_mode": sec.CaptchaMode,
			"site_key":     sec.SiteKey,
		}
		if sec.CaptchaMode == "builtin" {
			id, question := newBuiltinCaptcha()
			resp["challenge_id"] = id
			resp["question"] = question
		}
		writeJSON(w, http.StatusOK, resp)
	})

	mux.HandleFunc("POST /api/v1/auth/login", func(w http.ResponseWriter, r *http.Request) {
		ip := clientIP(r)
		if ban, banned := store.IsIPBanned(ip); banned {
			msg := "IP Anda diblokir sementara (2 jam) karena percobaan login gagal berulang"
			if ban.Permanent {
				msg = "IP Anda diblokir oleh administrator"
			}
			writeJSON(w, http.StatusForbidden, map[string]any{"error": msg})
			return
		}
		if geoCfg := loadGeoIPConfig(store); geoCfg.Enabled && !store.IsIPWhitelisted(ip) {
			country := geoSvc.LookupCountry(ip, r.Header.Get("CF-IPCountry"))
			if isCountryBlocked(geoCfg, country) {
				store.LogAudit(nil, "auth.geo_blocked", "Country "+country+" blocked", ip)
				writeJSON(w, http.StatusForbidden, map[string]any{"error": "Akses dari negara (" + country + ") dibatasi oleh kebijakan keamanan server"})
				return
			}
		}
		if !authMgr.AllowLoginAttempt(ip) {
			writeJSON(w, http.StatusTooManyRequests, map[string]any{"error": "too many login attempts, try again later"})
			return
		}
		var req struct {
			Username     string `json:"username"`
			Password     string `json:"password"`
			CaptchaID    string `json:"captcha_id"`
			CaptchaToken string `json:"captcha_token"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		sec := loadLoginSecurity(store)
		if !verifyLoginCaptcha(r.Context(), sec, req.CaptchaID, req.CaptchaToken, ip) {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "verifikasi CAPTCHA gagal atau kedaluwarsa"})
			return
		}
		ident := strings.TrimSpace(req.Username)
		var u *db.User
		var err error
		if strings.Contains(ident, "@") {
			u, err = store.GetUserByEmail(ident)
		} else {
			u, err = store.GetUserByUsername(ident)
		}
		if err != nil {
			auth.DummyCheckPassword(req.Password)
			recordLoginFailure(store, ip, ident)
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "invalid credentials"})
			return
		}
		if !auth.CheckPassword(u.PasswordHash, req.Password) || u.Status != "active" {
			recordLoginFailure(store, ip, ident)
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "invalid credentials"})
			return
		}
		clearLoginFailure(ip)
		token, err := authMgr.CreateSession(u)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "session error", err)
			return
		}
		isHTTPS := r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
		http.SetCookie(w, &http.Cookie{
			Name:     "panel_session",
			Value:    token,
			Path:     "/",
			HttpOnly: true,
			Secure:   isHTTPS,
			SameSite: http.SameSiteLaxMode,
			MaxAge:   86400,
		})
		store.LogAudit(&u.ID, "auth.login", u.Username, ip)
		writeJSON(w, http.StatusOK, map[string]any{"user": u})
	})

	mux.HandleFunc("POST /api/v1/auth/forgot-password", func(w http.ResponseWriter, r *http.Request) {
		ip := clientIP(r)
		if !authMgr.AllowLoginAttempt(ip) {
			writeJSON(w, http.StatusTooManyRequests, map[string]any{"error": "terlalu banyak percobaan, coba lagi nanti"})
			return
		}
		var req struct {
			Email string `json:"email"`
		}
		if err := decodeJSON(w, r, &req); err != nil || !strings.Contains(req.Email, "@") {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "email valid wajib diisi"})
			return
		}
		rawSMTP, err := store.GetSetting("smtp_config")
		if err != nil || rawSMTP == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "SMTP belum dikonfigurasi. Hubungi administrator server untuk reset password."})
			return
		}
		var smtpCfg notify.SMTPConfig
		if err := json.Unmarshal([]byte(rawSMTP), &smtpCfg); err != nil || smtpCfg.Validate() != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "konfigurasi SMTP belum valid"})
			return
		}
		if u, err := store.GetUserByEmail(strings.TrimSpace(req.Email)); err == nil && u.Status == "active" {
			code := newResetCode(u.Email)
			body := fmt.Sprintf("Halo %s,\n\nKode reset password NusaPanel Anda adalah:\n\n%s\n\nKode ini berlaku selama 15 menit. Abaikan email ini jika Anda tidak meminta reset password.", u.Username, code)
			_ = notify.SendEmail(smtpCfg, u.Email, "Reset Password NusaPanel", body)
			store.LogAudit(&u.ID, "auth.forgot_password", u.Email, ip)
		}
		writeJSON(w, http.StatusOK, map[string]any{"message": "Jika email terdaftar dan aktif, kode reset password telah dikirim."})
	})

	mux.HandleFunc("POST /api/v1/auth/reset-password", func(w http.ResponseWriter, r *http.Request) {
		ip := clientIP(r)
		if !authMgr.AllowLoginAttempt(ip) {
			writeJSON(w, http.StatusTooManyRequests, map[string]any{"error": "terlalu banyak percobaan, coba lagi nanti"})
			return
		}
		var req struct {
			Email       string `json:"email"`
			Code        string `json:"code"`
			NewPassword string `json:"new_password"`
		}
		if err := decodeJSON(w, r, &req); err != nil || req.Email == "" || req.Code == "" || len(req.NewPassword) < 8 {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "email, kode reset, dan password baru (min 8 karakter) wajib diisi"})
			return
		}
		if !verifyResetCode(req.Email, req.Code) {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "kode reset tidak valid atau sudah kedaluwarsa"})
			return
		}
		u, err := store.GetUserByEmail(strings.TrimSpace(req.Email))
		if err != nil || u.Status != "active" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "akun tidak ditemukan"})
			return
		}
		hash, err := auth.HashPassword(req.NewPassword)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "gagal memproses password", err)
			return
		}
		if err := store.UpdateUserPassword(u.ID, hash); err != nil {
			writeErr(w, http.StatusInternalServerError, "gagal memperbarui password", err)
			return
		}
		store.LogAudit(&u.ID, "auth.reset_password", u.Email, ip)
		writeJSON(w, http.StatusOK, map[string]any{"message": "Password berhasil diperbarui. Silakan login kembali."})
	})

	mux.HandleFunc("GET /api/v1/security/login-settings", authMgr.RequirePerm("*", func(w http.ResponseWriter, r *http.Request) {
		sec := loadLoginSecurity(store)
		writeJSON(w, http.StatusOK, map[string]any{
			"captcha_mode": sec.CaptchaMode,
			"site_key":     sec.SiteKey,
			"has_secret":   sec.SecretKey != "",
		})
	}))

	mux.HandleFunc("POST /api/v1/security/login-settings", authMgr.RequirePerm("*", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			CaptchaMode string `json:"captcha_mode"`
			SiteKey     string `json:"site_key"`
			SecretKey   string `json:"secret_key"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		switch req.CaptchaMode {
		case "off", "builtin", "turnstile", "recaptcha":
		default:
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "captcha_mode harus off, builtin, turnstile, atau recaptcha"})
			return
		}
		existing := loadLoginSecurity(store)
		if req.SecretKey == "" {
			req.SecretKey = existing.SecretKey
		}
		sec := loginSecurityConfig{
			CaptchaMode: req.CaptchaMode,
			SiteKey:     strings.TrimSpace(req.SiteKey),
			SecretKey:   strings.TrimSpace(req.SecretKey),
		}
		b, _ := json.Marshal(sec)
		if err := store.SetSetting("login_security", string(b)); err != nil {
			writeErr(w, http.StatusInternalServerError, "gagal menyimpan pengaturan login", err)
			return
		}
		u := auth.UserFromContext(r.Context())
		store.LogAudit(&u.ID, "security.login_settings", sec.CaptchaMode, clientIP(r))
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "captcha_mode": sec.CaptchaMode})
	}))

	mux.HandleFunc("POST /api/v1/auth/logout", func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie("panel_session"); err == nil {
			authMgr.DeleteSession(c.Value)
		}
		http.SetCookie(w, &http.Cookie{Name: "panel_session", Value: "", Path: "/", MaxAge: -1})
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	})

	mux.HandleFunc("GET /api/v1/auth/me", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"user": auth.UserFromContext(r.Context())})
	}))

	mux.HandleFunc("GET /api/v1/system/info", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		var info ipc.SystemInfoResult
		if err := agentClient.Call("system.info", nil, &info); err != nil {
			writeErr(w, http.StatusServiceUnavailable, "agent unavailable", err)
			return
		}
		writeJSON(w, http.StatusOK, info)
	}))

	mux.HandleFunc("GET /api/v1/system/timezone", authMgr.RequirePerm("*", func(w http.ResponseWriter, r *http.Request) {
		var res map[string]any
		if err := agentClient.Call("system.timezone_get", nil, &res); err != nil {
			writeErr(w, http.StatusBadGateway, "gagal membaca zona waktu server", err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	}))

	mux.HandleFunc("POST /api/v1/system/timezone", authMgr.RequirePerm("*", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Timezone string `json:"timezone"`
			NTP      *bool  `json:"ntp"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		req.Timezone = strings.TrimSpace(req.Timezone)
		if req.Timezone == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "timezone wajib diisi"})
			return
		}
		var res map[string]any
		if err := agentClient.Call("system.timezone_set", map[string]any{
			"timezone": req.Timezone,
			"ntp":      req.NTP,
		}, &res); err != nil {
			writeErr(w, http.StatusBadGateway, "gagal mengubah zona waktu server", err)
			return
		}
		_ = os.Setenv("TZ", req.Timezone)
		if loc, err := time.LoadLocation(req.Timezone); err == nil {
			time.Local = loc
		}
		u := auth.UserFromContext(r.Context())
		store.LogAudit(&u.ID, "system.timezone_set", req.Timezone, clientIP(r))
		writeJSON(w, http.StatusOK, res)
	}))

	mux.HandleFunc("GET /api/v1/system/update-check", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		repo := strings.TrimSpace(r.URL.Query().Get("repo"))
		if repo == "" {
			repo = strings.TrimSpace(os.Getenv("NUSAPANEL_REPO"))
		}
		if repo == "" {
			repo = "usman82/nusapanel"
		}
		if !githubRepoPattern.MatchString(repo) {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "format repo GitHub tidak valid (gunakan owner/repo)"})
			return
		}
		apiURL := fmt.Sprintf("https://api.github.com/repos/%s/releases/latest", repo)
		req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, apiURL, nil)
		if err != nil {
			writeJSON(w, http.StatusOK, map[string]any{
				"current_version": panelVersion,
				"repo":            repo,
				"status":          "error",
				"message":         "gagal menyiapkan permintaan cek update",
			})
			return
		}
		req.Header.Set("Accept", "application/vnd.github+json")
		req.Header.Set("User-Agent", "NusaPanel/"+panelVersion)
		client := &http.Client{Timeout: 8 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			writeJSON(w, http.StatusOK, map[string]any{
				"current_version": panelVersion,
				"repo":            repo,
				"status":          "unreachable",
				"message":         "tidak dapat menghubungi GitHub API saat ini",
			})
			return
		}
		defer resp.Body.Close()
		if resp.StatusCode == http.StatusNotFound {
			writeJSON(w, http.StatusOK, map[string]any{
				"current_version": panelVersion,
				"repo":            repo,
				"status":          "no_release",
				"has_update":      false,
				"message":         "repo belum memiliki GitHub Release atau belum dipublikasikan",
			})
			return
		}
		if resp.StatusCode != http.StatusOK {
			writeJSON(w, http.StatusOK, map[string]any{
				"current_version": panelVersion,
				"repo":            repo,
				"status":          "error",
				"message":         fmt.Sprintf("GitHub API mengembalikan status %d", resp.StatusCode),
			})
			return
		}
		var rel struct {
			TagName     string `json:"tag_name"`
			HTMLURL     string `json:"html_url"`
			PublishedAt string `json:"published_at"`
			Body        string `json:"body"`
		}
		if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&rel); err != nil {
			writeJSON(w, http.StatusOK, map[string]any{
				"current_version": panelVersion,
				"repo":            repo,
				"status":          "error",
				"message":         "gagal membaca respons rilis GitHub",
			})
			return
		}
		latest := strings.TrimPrefix(strings.TrimSpace(rel.TagName), "v")
		current := strings.TrimPrefix(strings.TrimSpace(panelVersion), "v")
		hasUpdate := latest != "" && latest != current
		writeJSON(w, http.StatusOK, map[string]any{
			"current_version": panelVersion,
			"latest_version":  rel.TagName,
			"has_update":      hasUpdate,
			"release_url":     rel.HTMLURL,
			"published_at":    rel.PublishedAt,
			"repo":            repo,
			"status":          "ok",
			"message":         map[bool]string{true: "Versi baru tersedia!", false: "NusaPanel sudah versi terbaru."}[hasUpdate],
		})
	}))

	mux.HandleFunc("POST /api/v1/system/update-apply", authMgr.RequirePerm("*", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Repo string `json:"repo"`
			Tag  string `json:"tag"`
		}
		if err := decodeJSON(w, r, &req); err != nil || strings.TrimSpace(req.Tag) == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "tag versi wajib diisi"})
			return
		}
		repo := strings.TrimSpace(req.Repo)
		if repo == "" {
			repo = strings.TrimSpace(os.Getenv("NUSAPANEL_REPO"))
		}
		if repo == "" {
			repo = "usman82/nusapanel"
		}
		var res map[string]any
		if err := agentClient.CallWithTimeout("system.self_update", map[string]any{"repo": repo, "tag": req.Tag}, &res, 2*time.Minute); err != nil {
			writeErr(w, http.StatusBadGateway, "gagal mengunduh/memasang update NusaPanel", err)
			return
		}
		u := auth.UserFromContext(r.Context())
		store.LogAudit(&u.ID, "system.self_update", repo+"@"+req.Tag, clientIP(r))
		writeJSON(w, http.StatusOK, res)
	}))

	mux.HandleFunc("GET /api/v1/users", authMgr.RequirePerm("user.create", func(w http.ResponseWriter, r *http.Request) {
		users, err := store.ListUsers()
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "database error", err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"users": users})
	}))

	mux.HandleFunc("POST /api/v1/users", authMgr.RequirePerm("user.create", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Username string `json:"username"`
			Email    string `json:"email"`
			Password string `json:"password"`
			Role     string `json:"role"`
		}
		if err := decodeJSON(w, r, &req); err != nil || ipc.ValidateUsername(req.Username) != nil || len(req.Password) < 8 || req.Email == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "valid username, email, and password (min 8 chars) required"})
			return
		}
		if req.Role == "" {
			req.Role = "user"
		}
		actor := auth.UserFromContext(r.Context())
		// Prevent privilege escalation: only superadmin may create superadmin or reseller
		if actor.Role != "superadmin" && req.Role != "user" {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": "only superadmin can assign privileged roles"})
			return
		}
		if req.Role != "user" && req.Role != "reseller" && req.Role != "superadmin" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid role"})
			return
		}
		hash, err := auth.HashPassword(req.Password)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "internal error", err)
			return
		}
		u, err := store.CreateUser(req.Username, req.Email, hash, req.Role)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "username or email already exists"})
			return
		}
		store.LogAudit(&actor.ID, "user.create", u.Username, clientIP(r))
		writeJSON(w, http.StatusCreated, map[string]any{"user": u})
	}))

	mux.HandleFunc("GET /api/v1/php/versions", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		var res map[string]any
		if err := agentClient.Call("php.versions", nil, &res); err != nil {
			writeErr(w, http.StatusServiceUnavailable, "agent unavailable", err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	}))

	mux.HandleFunc("GET /api/v1/php/config", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		ver := r.URL.Query().Get("version")
		var res map[string]any
		if err := agentClient.Call("php.config_get", map[string]any{"version": ver}, &res); err != nil {
			writeErr(w, http.StatusBadGateway, "failed to load php config", err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	}))

	mux.HandleFunc("POST /api/v1/php/config", authMgr.RequirePerm("*", func(w http.ResponseWriter, r *http.Request) {
		var req map[string]any
		if err := decodeJSON(w, r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		if err := agentClient.Call("php.config_set", req, nil); err != nil {
			writeErr(w, http.StatusBadGateway, "failed to save php config", err)
			return
		}
		u := auth.UserFromContext(r.Context())
		store.LogAudit(&u.ID, "php.config", fmt.Sprint(req["version"]), clientIP(r))
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("GET /api/v1/php/extensions", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		ver := r.URL.Query().Get("version")
		if ver == "" {
			ver = "8.3"
		}
		var res map[string]any
		if err := agentClient.Call("php.ext_list", map[string]any{"version": ver}, &res); err != nil {
			writeErr(w, http.StatusBadGateway, "failed to list php extensions", err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	}))

	mux.HandleFunc("POST /api/v1/php/extensions/install", authMgr.RequirePerm("*", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Version string `json:"version"`
			Ext     string `json:"ext"`
		}
		if err := decodeJSON(w, r, &req); err != nil || req.Version == "" || req.Ext == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "version and ext required"})
			return
		}
		var res map[string]any
		if err := agentClient.CallWithTimeout("php.ext_install", req, &res, 3*time.Minute); err != nil {
			writeErr(w, http.StatusBadGateway, "failed to install php extension", err)
			return
		}
		u := auth.UserFromContext(r.Context())
		store.LogAudit(&u.ID, "php.ext_install", req.Version+":"+req.Ext, clientIP(r))
		writeJSON(w, http.StatusOK, res)
	}))

	mux.HandleFunc("POST /api/v1/php/extensions/remove", authMgr.RequirePerm("*", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Version string `json:"version"`
			Ext     string `json:"ext"`
		}
		if err := decodeJSON(w, r, &req); err != nil || req.Version == "" || req.Ext == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "version and ext required"})
			return
		}
		var res map[string]any
		if err := agentClient.CallWithTimeout("php.ext_remove", req, &res, 3*time.Minute); err != nil {
			writeErr(w, http.StatusBadGateway, "failed to remove php extension", err)
			return
		}
		u := auth.UserFromContext(r.Context())
		store.LogAudit(&u.ID, "php.ext_remove", req.Version+":"+req.Ext, clientIP(r))
		writeJSON(w, http.StatusOK, res)
	}))

	mux.HandleFunc("GET /api/v1/services", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		var res map[string]any
		if err := agentClient.Call("service.list", nil, &res); err != nil {
			writeErr(w, http.StatusServiceUnavailable, "agent unavailable", err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	}))

	mux.HandleFunc("POST /api/v1/services/control", authMgr.RequirePerm("*", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Service string `json:"service"`
			Action  string `json:"action"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		if err := agentClient.Call("service.control", req, nil); err != nil {
			writeErr(w, http.StatusBadGateway, "service control failed", err)
			return
		}
		u := auth.UserFromContext(r.Context())
		store.LogAudit(&u.ID, "service.control", req.Service+":"+req.Action, clientIP(r))
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("POST /api/v1/modules/install", authMgr.RequirePerm("*", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Module string `json:"module"`
		}
		if err := decodeJSON(w, r, &req); err != nil || req.Module == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "module required"})
			return
		}
		var res map[string]any
		if err := agentClient.CallWithTimeout("module.install", req, &res, 5*time.Minute); err != nil {
			writeErr(w, http.StatusBadGateway, "module install failed", err)
			return
		}
		u := auth.UserFromContext(r.Context())
		store.LogAudit(&u.ID, "module.install", req.Module, clientIP(r))
		writeJSON(w, http.StatusOK, res)
	}))

	mux.HandleFunc("POST /api/v1/system/upgrade", authMgr.RequirePerm("*", func(w http.ResponseWriter, r *http.Request) {
		var res map[string]any
		if err := agentClient.CallWithTimeout("system.upgrade", nil, &res, 5*time.Minute); err != nil {
			writeErr(w, http.StatusBadGateway, "system upgrade failed", err)
			return
		}
		u := auth.UserFromContext(r.Context())
		store.LogAudit(&u.ID, "system.upgrade", "os", clientIP(r))
		writeJSON(w, http.StatusOK, res)
	}))

	mux.HandleFunc("GET /api/v1/websites", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		u := auth.UserFromContext(r.Context())
		sites, err := store.ListWebsites(u.ID, isPrivileged(u))
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "database error", err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"websites": sites})
	}))

	mux.HandleFunc("POST /api/v1/websites", authMgr.RequirePerm("site.create", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Domain         string `json:"domain"`
			Engine         string `json:"engine"`
			RuntimeType    string `json:"runtime_type"`
			RuntimeVersion string `json:"runtime_version"`
			ProxyPort      int    `json:"proxy_port"`
			OwnerUserID    int64  `json:"owner_user_id"`
			QuotaStorageMB int    `json:"quota_storage_mb"`
			QuotaBWGB      int    `json:"quota_bw_gb"`
			LimitRAMMB     int    `json:"limit_ram_mb"`
			LimitCPUPct    int    `json:"limit_cpu_pct"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		if err := ipc.ValidateDomain(req.Domain); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		if req.Engine == "" {
			req.Engine = "nginx"
		}
		if req.RuntimeType == "" {
			req.RuntimeType = "php"
		}
		if req.RuntimeType == "php" && req.RuntimeVersion == "" {
			req.RuntimeVersion = "8.3"
		}
		u := auth.UserFromContext(r.Context())
		targetUID := u.ID
		targetUsername := u.Username
		if req.OwnerUserID > 0 && isPrivileged(u) && req.OwnerUserID != u.ID {
			if uname, err := store.GetUsernameByID(req.OwnerUserID); err == nil && uname != "" {
				targetUID = req.OwnerUserID
				targetUsername = uname
			} else {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "pemilik user tidak ditemukan"})
				return
			}
		}
		if existing, _ := store.GetWebsiteForUser(req.Domain, u.ID, true); existing != nil {
			writeJSON(w, http.StatusConflict, map[string]any{"error": "domain already registered"})
			return
		}
		var agentRes map[string]any
		err := agentClient.Call("vhost.create", ipc.CreateVhostParams{
			Domain:         req.Domain,
			User:           targetUsername,
			Engine:         req.Engine,
			Runtime:        req.RuntimeType,
			RuntimeVersion: req.RuntimeVersion,
			ProxyPort:      req.ProxyPort,
		}, &agentRes)
		if err != nil {
			writeErr(w, http.StatusBadGateway, "failed to provision website", err)
			return
		}
		docRoot, _ := agentRes["doc_root"].(string)
		site, err := store.CreateWebsite(targetUID, req.Domain, docRoot, req.Engine, req.RuntimeType, req.RuntimeVersion)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "failed to save website", err)
			return
		}
		if req.QuotaStorageMB > 0 || req.QuotaBWGB > 0 || req.LimitRAMMB > 0 || req.LimitCPUPct > 0 {
			_ = store.UpdateWebsiteLimits(site.Domain, req.QuotaStorageMB, req.QuotaBWGB, req.LimitRAMMB, req.LimitCPUPct)
			site.QuotaStorageMB = req.QuotaStorageMB
			site.QuotaBWGB = req.QuotaBWGB
			site.LimitRAMMB = req.LimitRAMMB
			site.LimitCPUPct = req.LimitCPUPct
			if req.LimitRAMMB > 0 || req.LimitCPUPct > 0 {
				_ = agentClient.Call("site.apply_limits", map[string]any{
					"domain":        site.Domain,
					"user":          targetUsername,
					"php_version":   site.RuntimeVersion,
					"limit_ram_mb":  req.LimitRAMMB,
					"limit_cpu_pct": req.LimitCPUPct,
				}, nil)
			}
		}
		store.LogAudit(&u.ID, "website.create", req.Domain, clientIP(r))
		writeJSON(w, http.StatusCreated, map[string]any{"website": site})
	}))

	mux.HandleFunc("POST /api/v1/websites/limits", authMgr.RequirePerm("site.create", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Domain         string `json:"domain"`
			QuotaStorageMB int    `json:"quota_storage_mb"`
			QuotaBWGB      int    `json:"quota_bw_gb"`
			LimitRAMMB     int    `json:"limit_ram_mb"`
			LimitCPUPct    int    `json:"limit_cpu_pct"`
		}
		if err := decodeJSON(w, r, &req); err != nil || strings.TrimSpace(req.Domain) == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "domain tidak valid"})
			return
		}
		u := auth.UserFromContext(r.Context())
		site, err := store.GetWebsiteForUser(req.Domain, u.ID, isPrivileged(u))
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "website tidak ditemukan"})
			return
		}
		if err := store.UpdateWebsiteLimits(site.Domain, req.QuotaStorageMB, req.QuotaBWGB, req.LimitRAMMB, req.LimitCPUPct); err != nil {
			writeErr(w, http.StatusInternalServerError, "gagal menyimpan limit resource", err)
			return
		}
		ownerUser, err := store.GetUsernameByID(site.UserID)
		if err != nil || ownerUser == "" {
			ownerUser = u.Username
		}
		if err := agentClient.Call("site.apply_limits", map[string]any{
			"domain":        site.Domain,
			"user":          ownerUser,
			"php_version":   site.RuntimeVersion,
			"limit_ram_mb":  req.LimitRAMMB,
			"limit_cpu_pct": req.LimitCPUPct,
		}, nil); err != nil {
			writeErr(w, http.StatusBadGateway, "gagal menerapkan limit ke service", err)
			return
		}
		store.LogAudit(&u.ID, "website.limits", fmt.Sprintf("%s storage=%dMB bw=%dGB ram=%dMB cpu=%d%%", site.Domain, req.QuotaStorageMB, req.QuotaBWGB, req.LimitRAMMB, req.LimitCPUPct), clientIP(r))
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("POST /api/v1/websites/docroot", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Domain string `json:"domain"`
			Mode   string `json:"mode"` // "standard" | "laravel"
		}
		if err := decodeJSON(w, r, &req); err != nil || strings.TrimSpace(req.Domain) == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "domain tidak valid"})
			return
		}
		if req.Mode != "standard" && req.Mode != "laravel" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "mode harus standard atau laravel"})
			return
		}
		u := auth.UserFromContext(r.Context())
		site, err := store.GetWebsiteForUser(req.Domain, u.ID, isPrivileged(u))
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "website tidak ditemukan"})
			return
		}
		ownerUser, err := store.GetUsernameByID(site.UserID)
		if err != nil || ownerUser == "" {
			ownerUser = u.Username
		}
		var res struct {
			DocRoot string `json:"doc_root"`
		}
		if err := agentClient.Call("vhost.set_docroot", map[string]any{
			"domain": site.Domain,
			"user":   ownerUser,
			"engine": site.WebEngine,
			"mode":   req.Mode,
		}, &res); err != nil {
			writeErr(w, http.StatusBadGateway, "gagal mengubah document root: "+err.Error(), err)
			return
		}
		if res.DocRoot != "" {
			_ = store.UpdateWebsiteDocRoot(site.Domain, res.DocRoot)
		}
		store.LogAudit(&u.ID, "website.docroot", site.Domain+" -> "+req.Mode, clientIP(r))
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "doc_root": res.DocRoot})
	}))

	mux.HandleFunc("GET /api/v1/websites/usage", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		domain := strings.TrimSpace(r.URL.Query().Get("domain"))
		u := auth.UserFromContext(r.Context())
		site, err := store.GetWebsiteForUser(domain, u.ID, isPrivileged(u))
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "website tidak ditemukan"})
			return
		}
		ownerUser, err := store.GetUsernameByID(site.UserID)
		if err != nil || ownerUser == "" {
			ownerUser = u.Username
		}
		var usage struct {
			StorageUsedMB float64 `json:"storage_used_mb"`
			BWUsedGB      float64 `json:"bw_used_gb"`
		}
		if err := agentClient.Call("site.usage", map[string]any{"domain": site.Domain, "user": ownerUser}, &usage); err != nil {
			writeErr(w, http.StatusBadGateway, "gagal menghitung pemakaian resource", err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"domain":           site.Domain,
			"storage_used_mb":  usage.StorageUsedMB,
			"bw_used_gb":       usage.BWUsedGB,
			"quota_storage_mb": site.QuotaStorageMB,
			"quota_bw_gb":      site.QuotaBWGB,
			"limit_ram_mb":     site.LimitRAMMB,
			"limit_cpu_pct":    site.LimitCPUPct,
		})
	}))

	mux.HandleFunc("GET /api/v1/websites/members", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		domain := strings.TrimSpace(r.URL.Query().Get("domain"))
		u := auth.UserFromContext(r.Context())
		site, err := store.GetWebsiteForUser(domain, u.ID, isPrivileged(u))
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "website tidak ditemukan"})
			return
		}
		if !isPrivileged(u) && site.UserID != u.ID {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": "hanya pemilik atau superadmin yang dapat melihat akses user"})
			return
		}
		members, err := store.ListWebsiteMembers(site.ID)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "gagal memuat akses user", err)
			return
		}
		if members == nil {
			members = []db.WebsiteMember{}
		}
		writeJSON(w, http.StatusOK, map[string]any{"members": members})
	}))

	mux.HandleFunc("POST /api/v1/websites/members", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Domain   string `json:"domain"`
			Username string `json:"username"`
			Role     string `json:"role"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		u := auth.UserFromContext(r.Context())
		site, err := store.GetWebsiteForUser(req.Domain, u.ID, isPrivileged(u))
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "website tidak ditemukan"})
			return
		}
		if !isPrivileged(u) && site.UserID != u.ID {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": "hanya pemilik atau superadmin yang dapat memberi akses"})
			return
		}
		targetUser, err := store.GetUserByUsername(strings.TrimSpace(req.Username))
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "user tidak ditemukan"})
			return
		}
		if targetUser.ID == site.UserID {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "user tersebut sudah menjadi pemilik domain"})
			return
		}
		if err := store.AddWebsiteMember(site.ID, targetUser.ID, req.Role); err != nil {
			writeErr(w, http.StatusInternalServerError, "gagal menambah akses user", err)
			return
		}
		store.LogAudit(&u.ID, "website.member_add", site.Domain+" -> "+targetUser.Username, clientIP(r))
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("DELETE /api/v1/websites/members", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Domain string `json:"domain"`
			UserID int64  `json:"user_id"`
		}
		if err := decodeJSON(w, r, &req); err != nil || req.UserID <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "domain dan user_id wajib diisi"})
			return
		}
		u := auth.UserFromContext(r.Context())
		site, err := store.GetWebsiteForUser(req.Domain, u.ID, isPrivileged(u))
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "website tidak ditemukan"})
			return
		}
		if !isPrivileged(u) && site.UserID != u.ID {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": "hanya pemilik atau superadmin yang dapat mencabut akses"})
			return
		}
		if err := store.RemoveWebsiteMember(site.ID, req.UserID); err != nil {
			writeErr(w, http.StatusInternalServerError, "gagal mencabut akses user", err)
			return
		}
		store.LogAudit(&u.ID, "website.member_remove", fmt.Sprintf("%s user#%d", site.Domain, req.UserID), clientIP(r))
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("POST /api/v1/account/password", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			OldPassword string `json:"old_password"`
			NewPassword string `json:"new_password"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		if len(req.NewPassword) < 8 {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "password baru minimal 8 karakter"})
			return
		}
		u := auth.UserFromContext(r.Context())
		if !auth.CheckPassword(u.PasswordHash, req.OldPassword) {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "password lama salah"})
			return
		}
		hash, err := auth.HashPassword(req.NewPassword)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "gagal memproses password", err)
			return
		}
		if err := store.UpdateUserPassword(u.ID, hash); err != nil {
			writeErr(w, http.StatusInternalServerError, "gagal menyimpan password", err)
			return
		}
		store.LogAudit(&u.ID, "account.password_change", u.Username, clientIP(r))
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("DELETE /api/v1/websites", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Domain string `json:"domain"`
			Engine string `json:"engine"`
		}
		if err := decodeJSON(w, r, &req); err != nil || req.Domain == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "domain required"})
			return
		}
		u := auth.UserFromContext(r.Context())
		site, err := store.GetWebsiteForUser(req.Domain, u.ID, isPrivileged(u))
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "website not found"})
			return
		}
		if err := agentClient.Call("vhost.delete", map[string]any{"domain": site.Domain, "engine": site.WebEngine}, nil); err != nil {
			writeErr(w, http.StatusBadGateway, "failed to remove vhost", err)
			return
		}
		if err := store.DeleteWebsite(site.Domain); err != nil {
			writeErr(w, http.StatusInternalServerError, "database error", err)
			return
		}
		store.LogAudit(&u.ID, "website.delete", site.Domain, clientIP(r))
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("POST /api/v1/websites/status", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Domain string `json:"domain"`
			Status string `json:"status"`
		}
		if err := decodeJSON(w, r, &req); err != nil || (req.Status != "active" && req.Status != "suspended") {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid status"})
			return
		}
		u := auth.UserFromContext(r.Context())
		if _, err := store.GetWebsiteForUser(req.Domain, u.ID, isPrivileged(u)); err != nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "website not found"})
			return
		}
		if err := store.UpdateWebsiteStatus(req.Domain, req.Status); err != nil {
			writeErr(w, http.StatusInternalServerError, "database error", err)
			return
		}
		store.LogAudit(&u.ID, "website.status", req.Domain+":"+req.Status, clientIP(r))
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("POST /api/v1/websites/php", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Domain  string `json:"domain"`
			Engine  string `json:"engine"`
			Version string `json:"version"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		u := auth.UserFromContext(r.Context())
		site, err := store.GetWebsiteForUser(req.Domain, u.ID, isPrivileged(u))
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "website not found"})
			return
		}
		if err := agentClient.Call("vhost.create", ipc.CreateVhostParams{
			Domain:         site.Domain,
			User:           u.Username,
			Engine:         site.WebEngine,
			Runtime:        "php",
			RuntimeVersion: req.Version,
		}, nil); err != nil {
			writeErr(w, http.StatusBadGateway, "failed to update php version", err)
			return
		}
		_ = store.UpdateWebsitePHP(site.Domain, req.Version)
		store.LogAudit(&u.ID, "website.php", site.Domain+":"+req.Version, clientIP(r))
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("POST /api/v1/websites/install-app", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			AppID   string `json:"app_id"`
			DocRoot string `json:"doc_root"`
			GitURL  string `json:"git_url"`
			Version string `json:"version"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		u := auth.UserFromContext(r.Context())
		// Verify doc_root belongs to one of the user's websites (prevents arbitrary doc_root write)
		sites, err := store.ListWebsites(u.ID, isPrivileged(u))
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "database error", err)
			return
		}
		var verifiedDocRoot string
		for _, s := range sites {
			if s.DocRoot == req.DocRoot {
				verifiedDocRoot = s.DocRoot
				break
			}
		}
		if verifiedDocRoot == "" {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": "website doc_root not owned by user"})
			return
		}
		var res map[string]any
		if err := agentClient.CallWithTimeout("site.app_install", map[string]any{
			"app_id":   req.AppID,
			"doc_root": verifiedDocRoot,
			"git_url":  req.GitURL,
			"version":  req.Version,
		}, &res, 3*time.Minute); err != nil {
			writeErr(w, http.StatusBadGateway, "app installation failed", err)
			return
		}
		store.LogAudit(&u.ID, "website.install_app", req.AppID+":"+verifiedDocRoot, clientIP(r))
		writeJSON(w, http.StatusOK, res)
	}))

	mux.HandleFunc("POST /api/v1/ssl/letsencrypt", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Domain    string `json:"domain"`
			Webroot   string `json:"webroot"`
			Email     string `json:"email"`
			AutoRenew bool   `json:"auto_renew"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		u := auth.UserFromContext(r.Context())
		site, err := store.GetWebsiteForUser(req.Domain, u.ID, isPrivileged(u))
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "website not found"})
			return
		}
		var res map[string]any
		if err := agentClient.CallWithTimeout("ssl.issue", map[string]any{
			"domain":     site.Domain,
			"webroot":    site.DocRoot,
			"email":      req.Email,
			"auto_renew": req.AutoRenew,
		}, &res, 3*time.Minute); err != nil {
			writeErr(w, http.StatusBadGateway, "ssl issue failed (pastikan domain mengarah ke IP VPS & proxy Cloudflare nonaktif sementara saat verifikasi)", err)
			return
		}
		_ = agentClient.Call("vhost.enable_ssl", map[string]any{
			"domain":          site.Domain,
			"user":            u.Username,
			"engine":          site.WebEngine,
			"runtime":         site.RuntimeType,
			"runtime_version": site.RuntimeVersion,
			"cert_path":       res["cert_path"],
			"key_path":        res["key_path"],
		}, nil)
		_ = store.UpdateWebsiteSSL(site.Domain, "letsencrypt", true, req.AutoRenew)
		store.LogAudit(&u.ID, "ssl.letsencrypt", site.Domain, clientIP(r))
		writeJSON(w, http.StatusOK, res)
	}))

	mux.HandleFunc("POST /api/v1/ssl/custom", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Domain   string `json:"domain"`
			CertPEM  string `json:"cert_pem"`
			KeyPEM   string `json:"key_pem"`
			CABundle string `json:"ca_bundle"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		u := auth.UserFromContext(r.Context())
		site, err := store.GetWebsiteForUser(req.Domain, u.ID, isPrivileged(u))
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "website not found"})
			return
		}
		var res map[string]any
		if err := agentClient.Call("ssl.upload_custom", map[string]any{
			"domain":    site.Domain,
			"cert_pem":  req.CertPEM,
			"key_pem":   req.KeyPEM,
			"ca_bundle": req.CABundle,
		}, &res); err != nil {
			writeErr(w, http.StatusBadGateway, "custom ssl failed", err)
			return
		}
		_ = agentClient.Call("vhost.enable_ssl", map[string]any{
			"domain":          site.Domain,
			"user":            u.Username,
			"engine":          site.WebEngine,
			"runtime":         site.RuntimeType,
			"runtime_version": site.RuntimeVersion,
			"cert_path":       res["cert_path"],
			"key_path":        res["key_path"],
		}, nil)
		_ = store.UpdateWebsiteSSL(site.Domain, "custom", true, false)
		store.LogAudit(&u.ID, "ssl.custom", site.Domain, clientIP(r))
		writeJSON(w, http.StatusOK, res)
	}))

	mux.HandleFunc("GET /api/v1/panel/ssl", authMgr.RequirePerm("*", func(w http.ResponseWriter, r *http.Request) {
		certPath := filepath.Join(cfg.DataDir, "ssl", "panel.crt")
		keyPath := filepath.Join(cfg.DataDir, "ssl", "panel.key")
		_, errC := os.Stat(certPath)
		_, errK := os.Stat(keyPath)
		dom, _ := store.GetSetting("panel_ssl_domain")
		writeJSON(w, http.StatusOK, map[string]any{
			"enabled": errC == nil && errK == nil,
			"domain":  dom,
		})
	}))

	mux.HandleFunc("POST /api/v1/panel/ssl/enable", authMgr.RequirePerm("*", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Domain    string `json:"domain"`
			Email     string `json:"email"`
			AutoRenew bool   `json:"auto_renew"`
		}
		if err := decodeJSON(w, r, &req); err != nil || req.Domain == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "domain wajib dipilih"})
			return
		}
		u := auth.UserFromContext(r.Context())
		site, err := store.GetWebsiteForUser(req.Domain, u.ID, isPrivileged(u))
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "website tidak ditemukan"})
			return
		}
		email := strings.TrimSpace(req.Email)
		if email == "" {
			email = u.Email
		}
		var res map[string]any
		if err := agentClient.CallWithTimeout("panel.enable_ssl", map[string]any{
			"domain":     site.Domain,
			"webroot":    site.DocRoot,
			"email":      email,
			"auto_renew": req.AutoRenew,
			"data_dir":   cfg.DataDir,
		}, &res, 3*time.Minute); err != nil {
			writeErr(w, http.StatusBadGateway, "gagal mengaktifkan SSL panel (pastikan domain mengarah ke IP VPS & proxy Cloudflare nonaktif sementara)", err)
			return
		}
		_ = store.SetSetting("panel_ssl_domain", site.Domain)
		store.LogAudit(&u.ID, "panel.ssl_enable", site.Domain, clientIP(r))
		writeJSON(w, http.StatusOK, res)
	}))

	mux.HandleFunc("POST /api/v1/panel/ssl/disable", authMgr.RequirePerm("*", func(w http.ResponseWriter, r *http.Request) {
		if err := agentClient.Call("panel.disable_ssl", map[string]any{"data_dir": cfg.DataDir}, nil); err != nil {
			writeErr(w, http.StatusBadGateway, "gagal menonaktifkan SSL panel", err)
			return
		}
		_ = store.SetSetting("panel_ssl_domain", "")
		u := auth.UserFromContext(r.Context())
		store.LogAudit(&u.ID, "panel.ssl_disable", "", clientIP(r))
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("GET /api/v1/apps", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		u := auth.UserFromContext(r.Context())
		apps, err := store.ListAppProcesses(u.ID, isPrivileged(u))
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "database error", err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"apps": apps})
	}))

	mux.HandleFunc("POST /api/v1/apps", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			WebsiteID int64  `json:"website_id"`
			Name      string `json:"name"`
			Runtime   string `json:"runtime"`
			WorkDir   string `json:"work_dir"`
			StartCmd  string `json:"start_cmd"`
			Port      int    `json:"port"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		u := auth.UserFromContext(r.Context())
		site, err := store.GetWebsiteByIDForUser(req.WebsiteID, u.ID, isPrivileged(u))
		if err != nil {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": "website not owned by user"})
			return
		}
		ownerUser := u.Username
		if parts := strings.Split(filepath.ToSlash(filepath.Clean(site.DocRoot)), "/"); len(parts) >= 4 && parts[1] == "home" && parts[3] == "web" && parts[2] != "" {
			ownerUser = parts[2]
		}
		baseWeb := filepath.Join("/home", ownerUser, "web")
		relWork := strings.TrimPrefix(filepath.Clean(req.WorkDir), baseWeb)
		safeWorkDir, err := filedrv.SafeJoin(baseWeb, relWork)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "work_dir must be inside user web directory"})
			return
		}
		var agentRes map[string]any
		err = agentClient.Call("app.create", map[string]any{
			"name":       req.Name,
			"runtime":    req.Runtime,
			"user":       ownerUser,
			"work_dir":   safeWorkDir,
			"exec_start": req.StartCmd,
			"port":       req.Port,
		}, &agentRes)
		if err != nil {
			writeErr(w, http.StatusBadGateway, "failed to create app", err)
			return
		}
		unit, _ := agentRes["unit"].(string)
		app, err := store.CreateAppProcess(req.WebsiteID, req.Name, req.Runtime, safeWorkDir, req.StartCmd, req.Port, unit)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "failed to save app", err)
			return
		}
		store.LogAudit(&u.ID, "app.create", req.Name, clientIP(r))
		writeJSON(w, http.StatusCreated, map[string]any{"app": app})
	}))

	mux.HandleFunc("POST /api/v1/apps/control", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Name   string `json:"name"`
			Action string `json:"action"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		u := auth.UserFromContext(r.Context())
		if _, err := store.GetAppForUser(req.Name, u.ID, isPrivileged(u)); err != nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "app not found"})
			return
		}
		if err := agentClient.Call("app.control", req, nil); err != nil {
			writeErr(w, http.StatusBadGateway, "app control failed", err)
			return
		}
		store.LogAudit(&u.ID, "app.control", req.Name+":"+req.Action, clientIP(r))
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("GET /api/v1/databases", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		u := auth.UserFromContext(r.Context())
		dbs, err := store.ListDatabaseRecords(u.ID, isPrivileged(u))
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "database error", err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"databases": dbs})
	}))

	mux.HandleFunc("POST /api/v1/databases", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Engine string `json:"engine"`
			DBName string `json:"db_name"`
			DBUser string `json:"db_user"`
			DBPass string `json:"db_pass"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		if req.Engine == "" {
			req.Engine = "mariadb"
		}
		u := auth.UserFromContext(r.Context())
		if err := agentClient.Call("db.create", map[string]any{
			"engine":   req.Engine,
			"db_name":  req.DBName,
			"db_user":  req.DBUser,
			"db_pass":  req.DBPass,
			"sys_user": u.Username,
		}, nil); err != nil {
			writeErr(w, http.StatusBadGateway, "database creation failed", err)
			return
		}
		rec, err := store.CreateDatabaseRecord(u.ID, req.DBName, req.DBUser, req.Engine)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "failed to record database", err)
			return
		}
		store.LogAudit(&u.ID, "db.create", req.DBName, clientIP(r))
		writeJSON(w, http.StatusCreated, map[string]any{"database": rec})
	}))

	mux.HandleFunc("DELETE /api/v1/databases", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			DBName string `json:"db_name"`
		}
		if err := decodeJSON(w, r, &req); err != nil || req.DBName == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "db_name required"})
			return
		}
		u := auth.UserFromContext(r.Context())
		rec, err := store.GetDatabaseForUser(req.DBName, u.ID, isPrivileged(u))
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "database not found"})
			return
		}
		if err := agentClient.Call("db.delete", map[string]any{
			"engine":   rec.Engine,
			"db_name":  rec.DBName,
			"db_user":  rec.DBUser,
			"sys_user": u.Username,
		}, nil); err != nil {
			writeErr(w, http.StatusBadGateway, "failed to drop database", err)
			return
		}
		if err := store.DeleteDatabaseRecord(rec.DBName, u.ID, isPrivileged(u)); err != nil {
			writeErr(w, http.StatusInternalServerError, "failed to delete database record", err)
			return
		}
		store.LogAudit(&u.ID, "db.delete", rec.DBName, clientIP(r))
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("POST /api/v1/databases/password", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			DBName  string `json:"db_name"`
			NewPass string `json:"new_pass"`
		}
		if err := decodeJSON(w, r, &req); err != nil || len(req.NewPass) < 6 {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "password baru minimal 6 karakter"})
			return
		}
		u := auth.UserFromContext(r.Context())
		rec, err := store.GetDatabaseForUser(req.DBName, u.ID, isPrivileged(u))
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "database tidak ditemukan"})
			return
		}
		if rec.Engine == "sqlite" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "SQLite tidak menggunakan password"})
			return
		}
		if err := agentClient.Call("db.reset_password", map[string]any{
			"engine":   rec.Engine,
			"db_name":  rec.DBName,
			"db_user":  rec.DBUser,
			"new_pass": req.NewPass,
		}, nil); err != nil {
			writeErr(w, http.StatusBadGateway, "gagal mengganti password database", err)
			return
		}
		store.LogAudit(&u.ID, "db.reset_password", rec.DBName, clientIP(r))
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("POST /api/v1/databases/remote", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Engine      string `json:"engine"`
			DBName      string `json:"db_name"`
			DBUser      string `json:"db_user"`
			DBPass      string `json:"db_pass"`
			AllowedHost string `json:"allowed_host"`
			Enable      bool   `json:"enable"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		u := auth.UserFromContext(r.Context())
		rec, err := store.GetDatabaseForUser(req.DBName, u.ID, isPrivileged(u))
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "database not found"})
			return
		}
		if err := agentClient.Call("db.remote", map[string]any{
			"engine":       rec.Engine,
			"db_name":      rec.DBName,
			"db_user":      rec.DBUser,
			"db_pass":      req.DBPass,
			"allowed_host": req.AllowedHost,
			"enable":       req.Enable,
		}, nil); err != nil {
			writeErr(w, http.StatusBadGateway, "failed to update remote access", err)
			return
		}
		_ = store.UpdateDatabaseRemote(rec.DBName, req.Enable, req.AllowedHost)
		store.LogAudit(&u.ID, "db.remote", rec.DBName, clientIP(r))
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("GET /api/v1/firewall/rules", authMgr.RequirePerm("firewall.edit", func(w http.ResponseWriter, r *http.Request) {
		rules, err := store.ListFirewallRules()
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "database error", err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"rules": rules})
	}))

	mux.HandleFunc("DELETE /api/v1/firewall/rules", authMgr.RequirePerm("firewall.edit", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID int64 `json:"id"`
		}
		if err := decodeJSON(w, r, &req); err != nil || req.ID <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "valid rule id required"})
			return
		}
		if rules, err := store.ListFirewallRules(); err == nil {
			for _, rl := range rules {
				if rl.ID == req.ID && rl.RuleType == "ip" && rl.Action == "block" {
					_ = agentClient.Call("fw.unblock_ip", map[string]any{"backend": rl.Backend, "ip": rl.Target}, nil)
					break
				}
			}
		}
		if err := store.DeleteFirewallRule(req.ID); err != nil {
			writeErr(w, http.StatusInternalServerError, "database error", err)
			return
		}
		u := auth.UserFromContext(r.Context())
		store.LogAudit(&u.ID, "firewall.delete_rule", fmt.Sprintf("%d", req.ID), clientIP(r))
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("POST /api/v1/firewall/unblock-ip", authMgr.RequirePerm("firewall.edit", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Backend string `json:"backend"`
			IP      string `json:"ip"`
		}
		if err := decodeJSON(w, r, &req); err != nil || !isValidIPOrCIDR(req.IP) {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "IP tidak valid"})
			return
		}
		if err := agentClient.Call("fw.unblock_ip", req, nil); err != nil {
			writeErr(w, http.StatusBadGateway, "gagal unblock IP di firewall", err)
			return
		}
		u := auth.UserFromContext(r.Context())
		store.LogAudit(&u.ID, "firewall.unblock_ip", strings.TrimSpace(req.IP), clientIP(r))
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("POST /api/v1/firewall/port", authMgr.RequirePerm("firewall.edit", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Backend   string `json:"backend"`
			Port      int    `json:"port"`
			PortRange string `json:"port_range"`
			Proto     string `json:"proto"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		if req.PortRange == "" && req.Port > 0 {
			req.PortRange = fmt.Sprintf("%d", req.Port)
		}
		if err := agentClient.Call("fw.allow_port", req, nil); err != nil {
			writeErr(w, http.StatusBadGateway, "firewall rule failed", err)
			return
		}
		_ = store.UpsertFirewallRule(req.Backend, "port", fmt.Sprintf("%s/%s", req.PortRange, req.Proto), "allow")
		u := auth.UserFromContext(r.Context())
		store.LogAudit(&u.ID, "firewall.allow_port", req.PortRange+"/"+req.Proto, clientIP(r))
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("POST /api/v1/firewall/deny-port", authMgr.RequirePerm("firewall.edit", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Backend   string `json:"backend"`
			PortRange string `json:"port_range"`
			Proto     string `json:"proto"`
		}
		if err := decodeJSON(w, r, &req); err != nil || req.PortRange == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "port_range required"})
			return
		}
		if err := agentClient.Call("fw.deny_port", req, nil); err != nil {
			writeErr(w, http.StatusBadGateway, "firewall rule failed", err)
			return
		}
		_ = store.UpsertFirewallRule(req.Backend, "port", fmt.Sprintf("%s/%s", req.PortRange, req.Proto), "deny")
		u := auth.UserFromContext(r.Context())
		store.LogAudit(&u.ID, "firewall.deny_port", req.PortRange+"/"+req.Proto, clientIP(r))
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("POST /api/v1/firewall/whitelist", authMgr.RequirePerm("firewall.edit", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Backend string `json:"backend"`
			IP      string `json:"ip"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		if err := agentClient.Call("fw.whitelist_ip", req, nil); err != nil {
			writeErr(w, http.StatusBadGateway, "firewall whitelist failed", err)
			return
		}
		_ = store.UpsertFirewallRule(req.Backend, "ip_block", req.IP, "allow")
		u := auth.UserFromContext(r.Context())
		store.LogAudit(&u.ID, "firewall.whitelist", req.IP, clientIP(r))
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("POST /api/v1/firewall/block", authMgr.RequirePerm("firewall.edit", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Backend string `json:"backend"`
			IP      string `json:"ip"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		if err := agentClient.Call("fw.block_ip", req, nil); err != nil {
			writeErr(w, http.StatusBadGateway, "firewall block failed", err)
			return
		}
		_ = store.UpsertFirewallRule(req.Backend, "ip_block", req.IP, "deny")
		u := auth.UserFromContext(r.Context())
		store.LogAudit(&u.ID, "firewall.block", req.IP, clientIP(r))
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("POST /api/v1/firewall/defaults", authMgr.RequirePerm("firewall.edit", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Backend string `json:"backend"`
			Profile string `json:"profile"`
			AdminIP string `json:"admin_ip"`
		}
		_ = decodeJSON(w, r, &req)
		if req.Profile == "" {
			req.Profile = "standard"
		}
		if err := agentClient.Call("fw.apply_defaults", req, nil); err != nil {
			writeErr(w, http.StatusBadGateway, "firewall defaults failed", err)
			return
		}
		allowList := []string{"22/tcp", "80/tcp", "443/tcp", "8443/tcp", "21/tcp"}
		denyList := []string{"3306/tcp", "5432/tcp", "6379/tcp"}
		if req.Profile == "powerful" {
			allowList = []string{"80/tcp", "443/tcp", "22/tcp", "8443/tcp"}
			denyList = []string{"21/tcp", "53/tcp", "53/udp", "3306/tcp", "5432/tcp", "6379/tcp", "27017/tcp", "11211/tcp"}
			if req.AdminIP != "" {
				_ = store.UpsertFirewallRule(req.Backend, "ip_block", req.AdminIP, "allow")
			}
		}
		for _, target := range allowList {
			_ = store.UpsertFirewallRule(req.Backend, "port", target, "allow")
		}
		for _, target := range denyList {
			_ = store.UpsertFirewallRule(req.Backend, "port", target, "deny")
		}
		u := auth.UserFromContext(r.Context())
		store.LogAudit(&u.ID, "firewall.defaults", req.Profile, clientIP(r))
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "profile": req.Profile})
	}))

	mux.HandleFunc("POST /api/v1/dns/zones", authMgr.RequirePerm("dns.manage", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Domain     string `json:"domain"`
			Nameserver string `json:"nameserver"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		if err := agentClient.Call("dns.create_zone", req, nil); err != nil {
			writeErr(w, http.StatusBadGateway, "dns zone creation failed", err)
			return
		}
		u := auth.UserFromContext(r.Context())
		store.LogAudit(&u.ID, "dns.create_zone", req.Domain, clientIP(r))
		writeJSON(w, http.StatusCreated, map[string]any{"ok": true})
	}))

	mux.HandleFunc("POST /api/v1/dns/records", authMgr.RequirePerm("dns.manage", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Domain  string `json:"domain"`
			Name    string `json:"name"`
			Type    string `json:"type"`
			TTL     int    `json:"ttl"`
			Content string `json:"content"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		if err := agentClient.Call("dns.add_record", req, nil); err != nil {
			writeErr(w, http.StatusBadGateway, "dns record failed", err)
			return
		}
		u := auth.UserFromContext(r.Context())
		store.LogAudit(&u.ID, "dns.add_record", req.Domain+":"+req.Type, clientIP(r))
		writeJSON(w, http.StatusCreated, map[string]any{"ok": true})
	}))

	mux.HandleFunc("GET /api/v1/files", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		u := auth.UserFromContext(r.Context())
		targetUser, relPath, ok := resolveFileTarget(store, u, r.URL.Query().Get("domain"), r.URL.Query().Get("path"))
		if !ok {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": "akses domain ditolak"})
			return
		}
		var res map[string]any
		if err := agentClient.Call("file.list", map[string]any{"user": targetUser, "rel_path": relPath}, &res); err != nil {
			writeErr(w, http.StatusBadGateway, "failed to list directory", err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	}))

	mux.HandleFunc("GET /api/v1/files/read", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		u := auth.UserFromContext(r.Context())
		targetUser, relPath, ok := resolveFileTarget(store, u, r.URL.Query().Get("domain"), r.URL.Query().Get("path"))
		if !ok {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": "akses domain ditolak"})
			return
		}
		var res map[string]any
		if err := agentClient.Call("file.read", map[string]any{"user": targetUser, "rel_path": relPath}, &res); err != nil {
			writeErr(w, http.StatusBadGateway, "failed to read file", err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	}))

	mux.HandleFunc("POST /api/v1/files/write", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			RelPath string `json:"rel_path"`
			Content string `json:"content"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		u := auth.UserFromContext(r.Context())
		if err := agentClient.Call("file.write", map[string]any{"user": u.Username, "rel_path": req.RelPath, "content": req.Content}, nil); err != nil {
			writeErr(w, http.StatusBadGateway, "failed to write file", err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("POST /api/v1/files/mkdir", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			RelPath string `json:"rel_path"`
		}
		if err := decodeJSON(w, r, &req); err != nil || req.RelPath == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "rel_path required"})
			return
		}
		u := auth.UserFromContext(r.Context())
		if err := agentClient.Call("file.mkdir", map[string]any{"user": u.Username, "rel_path": req.RelPath}, nil); err != nil {
			writeErr(w, http.StatusBadGateway, "failed to create directory", err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("POST /api/v1/files/upload-chunk", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 12<<20)
		if err := r.ParseMultipartForm(10 << 20); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid chunk form"})
			return
		}
		file, hdr, err := r.FormFile("file")
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "chunk file required"})
			return
		}
		defer file.Close()
		b, err := io.ReadAll(io.LimitReader(file, 8<<20))
		if err != nil {
			writeErr(w, http.StatusBadRequest, "failed to read chunk", err)
			return
		}
		chunkIdx, _ := strconv.Atoi(r.FormValue("chunk_index"))
		totalSize, _ := strconv.ParseInt(r.FormValue("total_size"), 10, 64)
		fname := strings.TrimSpace(r.FormValue("filename"))
		if fname == "" {
			fname = hdr.Filename
		}
		fname = filepath.Base(fname)
		dirClean := strings.TrimLeft(filepath.ToSlash(filepath.Clean("/"+r.FormValue("dir"))), "/")
		u := auth.UserFromContext(r.Context())
		if chunkIdx == 0 {
			if parts := strings.SplitN(dirClean, "/", 2); len(parts) > 0 && parts[0] != "" && parts[0] != "." {
				if site, serr := store.GetWebsiteForUser(parts[0], u.ID, isPrivileged(u)); serr == nil && site.QuotaStorageMB > 0 {
					ownerUser, _ := store.GetUsernameByID(site.UserID)
					if ownerUser == "" {
						ownerUser = u.Username
					}
					var usage struct {
						StorageUsedMB float64 `json:"storage_used_mb"`
					}
					if agentClient.Call("site.usage", map[string]any{"domain": site.Domain, "user": ownerUser}, &usage) == nil {
						if usage.StorageUsedMB+(float64(totalSize)/1024/1024) > float64(site.QuotaStorageMB) {
							writeJSON(w, http.StatusForbidden, map[string]any{"error": fmt.Sprintf("Kuota storage domain %s (%d MB) sudah penuh", site.Domain, site.QuotaStorageMB)})
							return
						}
					}
				}
			}
		}
		relPath := filepath.Join(r.FormValue("dir"), fname)
		if err := agentClient.CallWithTimeout("file.write_chunk", map[string]any{
			"user":        u.Username,
			"rel_path":    relPath,
			"content_b64": base64.StdEncoding.EncodeToString(b),
			"reset":       chunkIdx == 0,
		}, nil, 60*time.Second); err != nil {
			writeErr(w, http.StatusBadGateway, "upload chunk failed", err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("POST /api/v1/files/upload", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 33<<20)
		if err := r.ParseMultipartForm(32 << 20); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid multipart form"})
			return
		}
		file, hdr, err := r.FormFile("file")
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "file required"})
			return
		}
		defer file.Close()
		b, err := io.ReadAll(io.LimitReader(file, 32<<20))
		if err != nil {
			writeErr(w, http.StatusBadRequest, "failed to read upload", err)
			return
		}
		dirClean := strings.TrimLeft(filepath.ToSlash(filepath.Clean("/"+r.FormValue("dir"))), "/")
		u := auth.UserFromContext(r.Context())
		if parts := strings.SplitN(dirClean, "/", 2); len(parts) > 0 && parts[0] != "" && parts[0] != "." {
			if site, serr := store.GetWebsiteForUser(parts[0], u.ID, isPrivileged(u)); serr == nil && site.QuotaStorageMB > 0 {
				ownerUser, _ := store.GetUsernameByID(site.UserID)
				if ownerUser == "" {
					ownerUser = u.Username
				}
				var usage struct {
					StorageUsedMB float64 `json:"storage_used_mb"`
				}
				if agentClient.Call("site.usage", map[string]any{"domain": site.Domain, "user": ownerUser}, &usage) == nil {
					if usage.StorageUsedMB+(float64(len(b))/1024/1024) > float64(site.QuotaStorageMB) {
						writeJSON(w, http.StatusForbidden, map[string]any{"error": fmt.Sprintf("Kuota storage domain %s (%d MB) sudah penuh", site.Domain, site.QuotaStorageMB)})
						return
					}
				}
			}
		}
		relPath := filepath.Join(r.FormValue("dir"), filepath.Base(hdr.Filename))
		if err := agentClient.CallWithTimeout("file.write", map[string]any{
			"user":        u.Username,
			"rel_path":    relPath,
			"content_b64": base64.StdEncoding.EncodeToString(b),
		}, nil, 60*time.Second); err != nil {
			writeErr(w, http.StatusBadGateway, "upload failed", err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "path": relPath})
	}))

	mux.HandleFunc("POST /api/v1/files/delete", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			RelPath string `json:"rel_path"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		u := auth.UserFromContext(r.Context())
		if err := agentClient.Call("file.delete", map[string]any{"user": u.Username, "rel_path": req.RelPath}, nil); err != nil {
			writeErr(w, http.StatusBadGateway, "delete failed", err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("POST /api/v1/files/rename", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			SrcRel string `json:"src_rel"`
			DstRel string `json:"dst_rel"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		u := auth.UserFromContext(r.Context())
		if err := agentClient.Call("file.rename", map[string]any{"user": u.Username, "src_rel": req.SrcRel, "dst_rel": req.DstRel}, nil); err != nil {
			writeErr(w, http.StatusBadGateway, "rename failed", err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("POST /api/v1/files/copy", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			SrcRel string `json:"src_rel"`
			DstRel string `json:"dst_rel"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		u := auth.UserFromContext(r.Context())
		if err := agentClient.Call("file.copy", map[string]any{"user": u.Username, "src_rel": req.SrcRel, "dst_rel": req.DstRel}, nil); err != nil {
			writeErr(w, http.StatusBadGateway, "copy failed", err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("POST /api/v1/files/chmod", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			RelPath string `json:"rel_path"`
			Mode    string `json:"mode"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		u := auth.UserFromContext(r.Context())
		if err := agentClient.Call("file.chmod", map[string]any{"user": u.Username, "rel_path": req.RelPath, "mode": req.Mode}, nil); err != nil {
			writeErr(w, http.StatusBadGateway, "chmod failed", err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("POST /api/v1/files/compress", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			RelPath string `json:"rel_path"`
			ZipRel  string `json:"zip_rel"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		u := auth.UserFromContext(r.Context())
		if err := agentClient.Call("file.compress", map[string]any{"user": u.Username, "rel_path": req.RelPath, "zip_rel": req.ZipRel}, nil); err != nil {
			writeErr(w, http.StatusBadGateway, "compress failed", err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	type extractJobState struct {
		UserID         int64     `json:"-"`
		Status         string    `json:"status"`
		FilesExtracted int       `json:"files_extracted"`
		BytesExtracted int64     `json:"bytes_extracted"`
		Error          string    `json:"error,omitempty"`
		UpdatedAt      time.Time `json:"-"`
	}
	var extractMu sync.Mutex
	extractJobs := map[string]*extractJobState{}

	mux.HandleFunc("POST /api/v1/files/extract", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ZipRel  string `json:"zip_rel"`
			DestRel string `json:"dest_rel"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		u := auth.UserFromContext(r.Context())
		jobID := fmt.Sprintf("ext-%d-%d", u.ID, time.Now().UnixNano())
		job := &extractJobState{
			UserID:    u.ID,
			Status:    "running",
			UpdatedAt: time.Now(),
		}
		extractMu.Lock()
		// Prune completed jobs older than 1 hour
		for k, v := range extractJobs {
			if v.Status != "running" && time.Since(v.UpdatedAt) > time.Hour {
				delete(extractJobs, k)
			}
		}
		extractJobs[jobID] = job
		extractMu.Unlock()

		go func(uid int64, uname, zipRel, destRel string, j *extractJobState) {
			var res map[string]any
			err := agentClient.CallWithTimeout("file.extract", map[string]any{
				"user":     uname,
				"zip_rel":  zipRel,
				"dest_rel": destRel,
			}, &res, 15*time.Minute)
			extractMu.Lock()
			defer extractMu.Unlock()
			j.UpdatedAt = time.Now()
			if err != nil {
				j.Status = "error"
				j.Error = err.Error()
				return
			}
			if v, ok := res["files_extracted"].(float64); ok {
				j.FilesExtracted = int(v)
			}
			if v, ok := res["bytes_extracted"].(float64); ok {
				j.BytesExtracted = int64(v)
			}
			j.Status = "done"
		}(u.ID, u.Username, req.ZipRel, req.DestRel, job)

		writeJSON(w, http.StatusAccepted, map[string]any{"ok": true, "job_id": jobID, "status": "running"})
	}))

	mux.HandleFunc("GET /api/v1/files/extract/status", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		u := auth.UserFromContext(r.Context())
		jobID := strings.TrimSpace(r.URL.Query().Get("id"))
		extractMu.Lock()
		job, ok := extractJobs[jobID]
		if !ok || job.UserID != u.ID {
			extractMu.Unlock()
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "extract job not found"})
			return
		}
		copyJob := *job
		extractMu.Unlock()
		writeJSON(w, http.StatusOK, copyJob)
	}))

	mux.HandleFunc("POST /api/v1/ftp/users", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			FTPUser  string `json:"ftp_user"`
			SubDir   string `json:"sub_dir"`
			Password string `json:"password"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		u := auth.UserFromContext(r.Context())
		baseWeb := filepath.Join("/home", u.Username, "web")
		homeDir, err := filedrv.SafeJoin(baseWeb, req.SubDir)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid sub_dir"})
			return
		}
		if err := agentClient.Call("ftp.create", map[string]any{
			"ftp_user": req.FTPUser,
			"sys_user": u.Username,
			"home_dir": homeDir,
			"password": req.Password,
		}, nil); err != nil {
			writeErr(w, http.StatusBadGateway, "ftp user creation failed", err)
			return
		}
		store.LogAudit(&u.ID, "ftp.create", req.FTPUser, clientIP(r))
		writeJSON(w, http.StatusCreated, map[string]any{"ok": true, "home_dir": homeDir})
	}))

	mux.HandleFunc("GET /api/v1/notify/smtp", authMgr.RequirePerm("*", func(w http.ResponseWriter, r *http.Request) {
		raw, err := store.GetSetting("smtp_config")
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "database error", err)
			return
		}
		if raw == "" {
			writeJSON(w, http.StatusOK, notify.SMTPConfig{Port: 587})
			return
		}
		var cfgSMTP notify.SMTPConfig
		_ = json.Unmarshal([]byte(raw), &cfgSMTP)
		cfgSMTP.Password = ""
		writeJSON(w, http.StatusOK, cfgSMTP)
	}))

	mux.HandleFunc("POST /api/v1/notify/smtp", authMgr.RequirePerm("*", func(w http.ResponseWriter, r *http.Request) {
		var cfgSMTP notify.SMTPConfig
		if err := decodeJSON(w, r, &cfgSMTP); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		if err := cfgSMTP.Validate(); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		b, _ := json.Marshal(cfgSMTP)
		if err := store.SetSetting("smtp_config", string(b)); err != nil {
			writeErr(w, http.StatusInternalServerError, "database error", err)
			return
		}
		u := auth.UserFromContext(r.Context())
		store.LogAudit(&u.ID, "smtp.save", cfgSMTP.Host, clientIP(r))
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("POST /api/v1/notify/test", authMgr.RequirePerm("*", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			To string `json:"to"`
		}
		if err := decodeJSON(w, r, &req); err != nil || req.To == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "recipient email required"})
			return
		}
		raw, _ := store.GetSetting("smtp_config")
		var cfgSMTP notify.SMTPConfig
		_ = json.Unmarshal([]byte(raw), &cfgSMTP)
		if err := notify.SendEmail(cfgSMTP, req.To, "Web Panel Notification Test", "Halo! Notifikasi SMTP dari Web Panel berhasil terhubung."); err != nil {
			writeErr(w, http.StatusBadGateway, "failed to send test email", err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("GET /api/v1/insights", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		ins, _ := store.Insights()
		writeJSON(w, http.StatusOK, ins)
	}))

	// --- Intrusion Log, Auto-Ban (3x -> 2h), GeoIP & Whitelist Manager ---
	mux.HandleFunc("GET /api/v1/security/intrusion", authMgr.RequirePerm("firewall.edit", func(w http.ResponseWriter, r *http.Request) {
		logs, err := store.ListSecurityLogs(100)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "gagal memuat log keamanan", err)
			return
		}
		bans, err := store.ListIPBans()
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "gagal memuat daftar IP terblokir", err)
			return
		}
		wl, err := store.ListIPWhitelist()
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "gagal memuat whitelist IP", err)
			return
		}
		type logView struct {
			db.SecurityLog
			Country string `json:"country"`
		}
		type banView struct {
			db.IPBan
			Country string `json:"country"`
		}
		countryCounts := map[string]int{}
		logViews := make([]logView, 0, len(logs))
		for _, l := range logs {
			c := geoSvc.LookupCountry(l.IPAddress, "")
			if c != "" && c != "LOCAL" && (strings.Contains(l.Action, "failed") || strings.Contains(l.Action, "ban") || strings.Contains(l.Action, "geo_blocked")) {
				countryCounts[c]++
			}
			logViews = append(logViews, logView{SecurityLog: l, Country: c})
		}
		banViews := make([]banView, 0, len(bans))
		for _, b := range bans {
			c := geoSvc.LookupCountry(b.IP, "")
			banViews = append(banViews, banView{IPBan: b, Country: c})
		}
		type countryStat struct {
			Country string `json:"country"`
			Count   int    `json:"count"`
		}
		topCountries := make([]countryStat, 0, len(countryCounts))
		for k, v := range countryCounts {
			topCountries = append(topCountries, countryStat{Country: k, Count: v})
		}
		for i := 0; i < len(topCountries); i++ {
			for j := i + 1; j < len(topCountries); j++ {
				if topCountries[j].Count > topCountries[i].Count {
					topCountries[i], topCountries[j] = topCountries[j], topCountries[i]
				}
			}
		}
		if len(topCountries) > 6 {
			topCountries = topCountries[:6]
		}
		if wl == nil {
			wl = []db.IPWhitelist{}
		}
		// Build aggregated per-IP attack summary table
		type attackRow struct {
			IP       string    `json:"ip"`
			Country  string    `json:"country"`
			Count    int       `json:"count"`
			Method   string    `json:"method"`
			Target   string    `json:"target"`
			Status   string    `json:"status"`
			LastSeen time.Time `json:"last_seen"`
		}
		bannedSet := map[string]string{}
		for _, b := range banViews {
			if b.Permanent {
				bannedSet[b.IP] = "Diblokir Permanen"
			} else {
				bannedSet[b.IP] = "Auto-Ban 2 Jam"
			}
		}
		aggMap := map[string]*attackRow{}
		for _, l := range logViews {
			if l.IPAddress == "" {
				continue
			}
			isAttack := strings.Contains(l.Action, "failed") || strings.Contains(l.Action, "ban") || strings.Contains(l.Action, "geo_blocked")
			if !isAttack {
				continue
			}
			method := "Percobaan Login Gagal"
			if strings.Contains(l.Action, "geo_blocked") {
				method = "Blokir GeoIP Negara"
			} else if strings.Contains(l.Action, "login_banned") {
				method = "Brute-Force (Auto-Ban)"
			} else if strings.Contains(l.Action, "ip.ban") {
				method = "Blokir Manual Admin"
			}
			row, exists := aggMap[l.IPAddress]
			if !exists {
				st := "Pantau"
				if bs, ok := bannedSet[l.IPAddress]; ok {
					st = bs
				} else if store.IsIPWhitelisted(l.IPAddress) {
					st = "Whitelist"
				}
				aggMap[l.IPAddress] = &attackRow{
					IP:       l.IPAddress,
					Country:  l.Country,
					Count:    1,
					Method:   method,
					Target:   l.Target,
					Status:   st,
					LastSeen: l.CreatedAt,
				}
			} else {
				row.Count++
				if l.CreatedAt.After(row.LastSeen) {
					row.LastSeen = l.CreatedAt
					row.Method = method
					if l.Target != "" {
						row.Target = l.Target
					}
				}
			}
		}
		attackSummary := make([]attackRow, 0, len(aggMap))
		for _, r := range aggMap {
			attackSummary = append(attackSummary, *r)
		}
		for i := 0; i < len(attackSummary); i++ {
			for j := i + 1; j < len(attackSummary); j++ {
				if attackSummary[j].Count > attackSummary[i].Count {
					attackSummary[i], attackSummary[j] = attackSummary[j], attackSummary[i]
				}
			}
		}
		if len(attackSummary) > 25 {
			attackSummary = attackSummary[:25]
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"logs":           logViews,
			"bans":           banViews,
			"whitelist":      wl,
			"top_countries":  topCountries,
			"attack_summary": attackSummary,
			"geoip_config":   loadGeoIPConfig(store),
			"geoip_status":   geoSvc.Status(),
			"your_ip":        clientIP(r),
		})
	}))

	mux.HandleFunc("POST /api/v1/security/geoip", authMgr.RequirePerm("firewall.edit", func(w http.ResponseWriter, r *http.Request) {
		var req geoIPConfig
		if err := decodeJSON(w, r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		if req.Mode != "whitelist" && req.Mode != "blacklist" {
			req.Mode = "whitelist"
		}
		cleanCodes := make([]string, 0, len(req.Countries))
		seen := map[string]bool{}
		for _, c := range req.Countries {
			code := strings.ToUpper(strings.TrimSpace(c))
			if len(code) == 2 && !seen[code] {
				seen[code] = true
				cleanCodes = append(cleanCodes, code)
			}
		}
		req.Countries = cleanCodes
		if req.Enabled && req.Mode == "whitelist" && len(req.Countries) == 0 {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "pilih minimal 1 negara jika mode whitelist diaktifkan"})
			return
		}
		if err := saveGeoIPConfig(store, req); err != nil {
			writeErr(w, http.StatusInternalServerError, "gagal menyimpan konfigurasi GeoIP", err)
			return
		}
		u := auth.UserFromContext(r.Context())
		store.LogAudit(&u.ID, "firewall.geoip", fmt.Sprintf("enabled=%v mode=%s countries=%s", req.Enabled, req.Mode, strings.Join(req.Countries, ",")), clientIP(r))
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "geoip_config": req})
	}))

	mux.HandleFunc("POST /api/v1/security/geoip/update-db", authMgr.RequirePerm("firewall.edit", func(w http.ResponseWriter, r *http.Request) {
		if err := geoSvc.DownloadDBIPLite(); err != nil {
			writeErr(w, http.StatusBadGateway, "gagal mengunduh database GeoIP DB-IP Lite", err)
			return
		}
		u := auth.UserFromContext(r.Context())
		store.LogAudit(&u.ID, "firewall.geoip_db_update", "dbip-country-lite.mmdb", clientIP(r))
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "geoip_status": geoSvc.Status()})
	}))

	mux.HandleFunc("GET /api/v1/security/ai-config", authMgr.RequirePerm("settings.edit", func(w http.ResponseWriter, r *http.Request) {
		cfg := loadAISecurityConfig(store)
		writeJSON(w, http.StatusOK, map[string]any{
			"provider":    cfg.Provider,
			"account_id":  cfg.AccountID,
			"model":       cfg.Model,
			"has_api_key": cfg.APIKey != "",
		})
	}))

	mux.HandleFunc("POST /api/v1/security/ai-config", authMgr.RequirePerm("settings.edit", func(w http.ResponseWriter, r *http.Request) {
		var req aiSecurityConfig
		if err := decodeJSON(w, r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		cur := loadAISecurityConfig(store)
		if req.Provider != "openrouter" && req.Provider != "cloudflare" {
			req.Provider = "openrouter"
		}
		if strings.TrimSpace(req.APIKey) != "" {
			cur.APIKey = strings.TrimSpace(req.APIKey)
		}
		cur.Provider = req.Provider
		cur.AccountID = strings.TrimSpace(req.AccountID)
		cur.Model = strings.TrimSpace(req.Model)
		if cur.Model == "" {
			if cur.Provider == "cloudflare" {
				cur.Model = "@cf/meta/llama-3.1-8b-instruct"
			} else {
				cur.Model = "meta-llama/llama-3.3-70b-instruct:free"
			}
		}
		if err := saveAISecurityConfig(store, cur); err != nil {
			writeErr(w, http.StatusInternalServerError, "gagal menyimpan konfigurasi AI", err)
			return
		}
		u := auth.UserFromContext(r.Context())
		store.LogAudit(&u.ID, "settings.ai_security", cur.Provider+"/"+cur.Model, clientIP(r))
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("POST /api/v1/security/ai-analyze", authMgr.RequirePerm("firewall.edit", func(w http.ResponseWriter, r *http.Request) {
		aiCfg := loadAISecurityConfig(store)
		if aiCfg.APIKey == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "API Key AI belum diatur (isi API Key OpenRouter Free/Berbayar atau Cloudflare AI terlebih dahulu)"})
			return
		}
		logs, _ := store.ListSecurityLogs(100)
		bans, _ := store.ListIPBans()
		var sb strings.Builder
		sb.WriteString("Ringkasan Keamanan NusaPanel (hanya aktivitas mencurigakan di luar IP Whitelist):\n")
		banCount := 0
		for _, b := range bans {
			if store.IsIPWhitelisted(b.IP) {
				continue
			}
			banCount++
			if banCount <= 15 {
				c := geoSvc.LookupCountry(b.IP, "")
				sb.WriteString(fmt.Sprintf("- BAN %s [%s] (%s)\n", b.IP, c, b.Reason))
			}
		}
		attackCount := 0
		for _, l := range logs {
			if l.IPAddress == "" || store.IsIPWhitelisted(l.IPAddress) {
				continue
			}
			isSuspicious := strings.Contains(l.Action, "failed") || strings.Contains(l.Action, "ban") || strings.Contains(l.Action, "geo_blocked")
			if !isSuspicious {
				continue
			}
			attackCount++
			if attackCount <= 60 {
				c := geoSvc.LookupCountry(l.IPAddress, "")
				sb.WriteString(fmt.Sprintf("- %s | %s [%s] | %s | %s\n", l.CreatedAt.Format("2006-01-02 15:04"), l.IPAddress, c, l.Action, l.Target))
			}
		}

		if banCount == 0 && attackCount == 0 {
			writeJSON(w, http.StatusOK, map[string]any{
				"ok":       true,
				"provider": aiCfg.Provider,
				"model":    aiCfg.Model,
				"analysis": "Tidak ditemukan aktivitas serangan mencurigakan di luar IP Whitelist.",
				"structured": &aiAnalysisStructured{
					Summary:         "Server aman: tidak ditemukan percobaan login gagal, pemblokiran GeoIP, atau serangan di luar IP Whitelist.",
					Rows:            []aiAnalysisRow{},
					Recommendations: []string{"Pertahankan IP Whitelist/CIDR untuk IP admin & Cloudflare.", "Pastikan SSL Full (Strict) dan Auto-Ban tetap aktif."},
				},
			})
			return
		}

		analysis, err := runAISecurityAnalysis(r.Context(), aiCfg, sb.String())
		if err != nil {
			writeErr(w, http.StatusBadGateway, "analisa AI gagal: "+err.Error(), err)
			return
		}
		structured := parseAISecurityJSON(analysis)
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":         true,
			"provider":   aiCfg.Provider,
			"model":      aiCfg.Model,
			"analysis":   analysis,
			"structured": structured,
		})
	}))

	mux.HandleFunc("POST /api/v1/security/ban", authMgr.RequirePerm("firewall.edit", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			IP        string `json:"ip"`
			Reason    string `json:"reason"`
			Permanent bool   `json:"permanent"`
			Hours     int    `json:"hours"`
		}
		if err := decodeJSON(w, r, &req); err != nil || !isValidIPOrCIDR(req.IP) {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "IP tidak valid"})
			return
		}
		if store.IsIPWhitelisted(strings.TrimSpace(req.IP)) {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "IP berada di whitelist; hapus dari whitelist dulu jika ingin memblokir"})
			return
		}
		if req.Reason == "" {
			req.Reason = "Diblokir manual oleh admin"
		}
		dur := 2 * time.Hour
		if req.Hours > 0 && req.Hours <= 720 {
			dur = time.Duration(req.Hours) * time.Hour
		}
		if err := store.BanIP(strings.TrimSpace(req.IP), req.Reason, 0, dur, req.Permanent); err != nil {
			writeErr(w, http.StatusInternalServerError, "gagal memblokir IP", err)
			return
		}
		u := auth.UserFromContext(r.Context())
		store.LogAudit(&u.ID, "ip.ban", strings.TrimSpace(req.IP)+" ("+req.Reason+")", clientIP(r))
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("POST /api/v1/security/unban", authMgr.RequirePerm("firewall.edit", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			IP string `json:"ip"`
		}
		if err := decodeJSON(w, r, &req); err != nil || strings.TrimSpace(req.IP) == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "ip wajib diisi"})
			return
		}
		targetIP := strings.TrimSpace(req.IP)
		if err := store.UnbanIP(targetIP); err != nil {
			writeErr(w, http.StatusInternalServerError, "gagal melepas blokir IP", err)
			return
		}
		clearLoginFailure(targetIP)
		u := auth.UserFromContext(r.Context())
		store.LogAudit(&u.ID, "ip.unban", targetIP, clientIP(r))
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("POST /api/v1/security/whitelist", authMgr.RequirePerm("firewall.edit", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			IP   string `json:"ip"`
			Note string `json:"note"`
		}
		if err := decodeJSON(w, r, &req); err != nil || !isValidIPOrCIDR(req.IP) {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "IP tidak valid"})
			return
		}
		targetIP := strings.TrimSpace(req.IP)
		if err := store.AddIPWhitelist(targetIP, strings.TrimSpace(req.Note)); err != nil {
			writeErr(w, http.StatusInternalServerError, "gagal menambah whitelist IP", err)
			return
		}
		clearLoginFailure(targetIP)
		u := auth.UserFromContext(r.Context())
		store.LogAudit(&u.ID, "ip.whitelist_add", targetIP, clientIP(r))
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("DELETE /api/v1/security/whitelist", authMgr.RequirePerm("firewall.edit", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			IP string `json:"ip"`
		}
		if err := decodeJSON(w, r, &req); err != nil || strings.TrimSpace(req.IP) == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "ip wajib diisi"})
			return
		}
		targetIP := strings.TrimSpace(req.IP)
		if err := store.RemoveIPWhitelist(targetIP); err != nil {
			writeErr(w, http.StatusInternalServerError, "gagal menghapus whitelist IP", err)
			return
		}
		u := auth.UserFromContext(r.Context())
		store.LogAudit(&u.ID, "ip.whitelist_remove", targetIP, clientIP(r))
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	// --- Backup & Restore + Google Drive + Scheduler ---
	mux.HandleFunc("GET /api/v1/backups", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		u := auth.UserFromContext(r.Context())
		domain := strings.TrimSpace(r.URL.Query().Get("domain"))
		list, err := store.ListBackups(u.ID, isPrivileged(u), domain)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "gagal mengambil daftar backup", err)
			return
		}
		if list == nil {
			list = []db.BackupRecord{}
		}
		writeJSON(w, http.StatusOK, map[string]any{"backups": list})
	}))

	mux.HandleFunc("POST /api/v1/backups", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Domain      string `json:"domain"`
			Scope       string `json:"scope"`
			Destination string `json:"destination"`
			DBName      string `json:"db_name"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		if req.Scope == "" {
			req.Scope = "full"
		}
		if req.Scope != "full" && req.Scope != "files" && req.Scope != "db" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "scope harus full, files, atau db"})
			return
		}
		if req.Destination == "" {
			req.Destination = "local"
		}
		if req.Destination != "local" && req.Destination != "gdrive" && req.Destination != "both" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "destination harus local, gdrive, atau both"})
			return
		}

		u := auth.UserFromContext(r.Context())
		site, err := store.GetWebsiteForUser(req.Domain, u.ID, isPrivileged(u))
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "website tidak ditemukan"})
			return
		}
		ownerUser, err := store.GetUsernameByID(site.UserID)
		if err != nil || ownerUser == "" {
			ownerUser = u.Username
		}

		dbName := strings.TrimSpace(req.DBName)
		dbEngine := ""
		if req.Scope != "files" {
			if dbName != "" {
				drec, derr := store.GetDatabaseForUser(dbName, u.ID, isPrivileged(u))
				if derr != nil {
					writeJSON(w, http.StatusNotFound, map[string]any{"error": "database tidak ditemukan"})
					return
				}
				dbName = drec.DBName
				dbEngine = drec.Engine
			} else {
				dbs, _ := store.ListDatabaseRecords(site.UserID, false)
				if len(dbs) > 0 {
					// Match domain prefix if possible, otherwise first DB owned by site owner
					domKey := strings.ReplaceAll(strings.Split(site.Domain, ".")[0], "-", "_")
					dbName = dbs[0].DBName
					dbEngine = dbs[0].Engine
					for _, d := range dbs {
						if strings.Contains(strings.ToLower(d.DBName), strings.ToLower(domKey)) {
							dbName = d.DBName
							dbEngine = d.Engine
							break
						}
					}
				}
			}
			if req.Scope == "db" && dbName == "" {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "pilih database terlebih dahulu untuk backup DB"})
				return
			}
		}

		rec, err := runBackupJob(store, agentClient, site, ownerUser, req.Scope, req.Destination, dbName, dbEngine)
		if err != nil {
			writeErr(w, http.StatusBadGateway, "backup gagal", err)
			return
		}
		store.LogAudit(&u.ID, "backup.create", site.Domain+" ("+req.Scope+"/"+req.Destination+")", clientIP(r))
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "backup": rec})
	}))

	mux.HandleFunc("POST /api/v1/backups/restore", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID int64 `json:"id"`
		}
		if err := decodeJSON(w, r, &req); err != nil || req.ID <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "id backup tidak valid"})
			return
		}
		u := auth.UserFromContext(r.Context())
		rec, err := store.GetBackupForUser(req.ID, u.ID, isPrivileged(u))
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "backup tidak ditemukan"})
			return
		}
		site, err := store.GetWebsiteForUser(rec.Domain, u.ID, isPrivileged(u))
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "website tidak ditemukan"})
			return
		}
		ownerUser, err := store.GetUsernameByID(site.UserID)
		if err != nil || ownerUser == "" {
			ownerUser = u.Username
		}

		archivePath := rec.FilePath
		downloadedTemp := false
		if archivePath == "" {
			if rec.GDriveFileID == "" {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "file backup lokal maupun Google Drive tidak tersedia"})
				return
			}
			gdCfg := loadGDriveConfig(store)
			if gdCfg.RefreshToken == "" {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Google Drive belum terhubung"})
				return
			}
			fileName := fmt.Sprintf("backup-%s-%d.tar.gz", rec.Domain, rec.ID)
			archivePath = filepath.Join(backupdrv.BackupRootDir, rec.Domain, fileName)
			if err := backupdrv.DownloadFromGDrive(gdCfg, rec.GDriveFileID, archivePath); err != nil {
				writeErr(w, http.StatusBadGateway, "gagal mengunduh backup dari Google Drive", err)
				return
			}
			downloadedTemp = true
		}

		var meta backupdrv.BackupMeta
		err = agentClient.CallWithTimeout("backup.restore", map[string]any{
			"archive_path": archivePath,
			"domain":       site.Domain,
			"user":         ownerUser,
			"engine":       site.WebEngine,
			"php_version":  site.RuntimeVersion,
			"db_name":      rec.DBName,
			"db_engine":    rec.DBEngine,
		}, &meta, 10*time.Minute)
		if downloadedTemp && rec.Destination == "gdrive" {
			_ = agentClient.Call("backup.delete_file", map[string]any{"archive_path": archivePath}, nil)
		}
		if err != nil {
			writeErr(w, http.StatusBadGateway, "restore gagal", err)
			return
		}

		_ = store.UpdateWebsiteStatus(site.Domain, "active")
		store.LogAudit(&u.ID, "backup.restore", site.Domain+" #"+strconv.FormatInt(rec.ID, 10), clientIP(r))
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":     true,
			"domain": site.Domain,
			"meta":   meta,
		})
	}))

	mux.HandleFunc("DELETE /api/v1/backups", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID int64 `json:"id"`
		}
		if err := decodeJSON(w, r, &req); err != nil || req.ID <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "id backup tidak valid"})
			return
		}
		u := auth.UserFromContext(r.Context())
		rec, err := store.GetBackupForUser(req.ID, u.ID, isPrivileged(u))
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "backup tidak ditemukan"})
			return
		}
		if rec.FilePath != "" {
			_ = agentClient.Call("backup.delete_file", map[string]any{"archive_path": rec.FilePath}, nil)
		}
		if rec.GDriveFileID != "" {
			gdCfg := loadGDriveConfig(store)
			if gdCfg.RefreshToken != "" {
				_ = backupdrv.DeleteFromGDrive(gdCfg, rec.GDriveFileID)
			}
		}
		if err := store.DeleteBackupRecord(rec.ID); err != nil {
			writeErr(w, http.StatusInternalServerError, "gagal menghapus data backup", err)
			return
		}
		store.LogAudit(&u.ID, "backup.delete", rec.Domain+" #"+strconv.FormatInt(rec.ID, 10), clientIP(r))
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("GET /api/v1/backups/download", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		idStr := r.URL.Query().Get("id")
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil || id <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "id tidak valid"})
			return
		}
		u := auth.UserFromContext(r.Context())
		rec, err := store.GetBackupForUser(id, u.ID, isPrivileged(u))
		if err != nil || rec.FilePath == "" {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "file backup lokal tidak ditemukan"})
			return
		}
		cleanPath := filepath.Clean(rec.FilePath)
		if !strings.HasPrefix(cleanPath, backupdrv.BackupRootDir+string(filepath.Separator)) {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": "akses ditolak"})
			return
		}
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filepath.Base(cleanPath)))
		http.ServeFile(w, r, cleanPath)
	}))

	mux.HandleFunc("GET /api/v1/backups/schedules", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		u := auth.UserFromContext(r.Context())
		list, err := store.ListBackupSchedules(u.ID, isPrivileged(u))
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "gagal memuat jadwal backup", err)
			return
		}
		if list == nil {
			list = []db.BackupSchedule{}
		}
		writeJSON(w, http.StatusOK, map[string]any{"schedules": list})
	}))

	mux.HandleFunc("POST /api/v1/backups/schedules", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Domain      string `json:"domain"`
			Enabled     bool   `json:"enabled"`
			Frequency   string `json:"frequency"`
			Scope       string `json:"scope"`
			Destination string `json:"destination"`
			KeepLocal   int    `json:"keep_local"`
			KeepCloud   int    `json:"keep_cloud"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		u := auth.UserFromContext(r.Context())
		site, err := store.GetWebsiteForUser(req.Domain, u.ID, isPrivileged(u))
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "website tidak ditemukan"})
			return
		}
		if req.Frequency != "hourly" && req.Frequency != "daily" && req.Frequency != "weekly" {
			req.Frequency = "daily"
		}
		if req.Scope != "full" && req.Scope != "files" && req.Scope != "db" {
			req.Scope = "full"
		}
		if req.Destination != "local" && req.Destination != "gdrive" && req.Destination != "both" {
			req.Destination = "local"
		}
		if req.KeepLocal < 0 {
			req.KeepLocal = 0
		}
		if req.KeepCloud < 0 {
			req.KeepCloud = 0
		}
		err = store.UpsertBackupSchedule(db.BackupSchedule{
			UserID:      site.UserID,
			Domain:      site.Domain,
			Enabled:     req.Enabled,
			Frequency:   req.Frequency,
			Scope:       req.Scope,
			Destination: req.Destination,
			KeepLocal:   req.KeepLocal,
			KeepCloud:   req.KeepCloud,
		})
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "gagal menyimpan jadwal backup", err)
			return
		}
		store.LogAudit(&u.ID, "backup.schedule", site.Domain+" ("+req.Frequency+")", clientIP(r))
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("GET /api/v1/backups/gdrive", authMgr.RequirePerm("settings.edit", func(w http.ResponseWriter, r *http.Request) {
		gdCfg := loadGDriveConfig(store)
		writeJSON(w, http.StatusOK, map[string]any{
			"configured": gdCfg.ClientID != "" && gdCfg.ClientSecret != "",
			"connected":  gdCfg.RefreshToken != "",
			"client_id":  gdCfg.ClientID,
			"folder":     "NusaPanel Backups",
		})
	}))

	mux.HandleFunc("POST /api/v1/backups/gdrive/connect", authMgr.RequirePerm("settings.edit", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ClientID     string `json:"client_id"`
			ClientSecret string `json:"client_secret"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		gdCfg := loadGDriveConfig(store)
		if strings.TrimSpace(req.ClientID) != "" {
			gdCfg.ClientID = strings.TrimSpace(req.ClientID)
		}
		if strings.TrimSpace(req.ClientSecret) != "" {
			gdCfg.ClientSecret = strings.TrimSpace(req.ClientSecret)
		}
		if gdCfg.ClientID == "" || gdCfg.ClientSecret == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Google Client ID dan Client Secret wajib diisi"})
			return
		}
		if err := saveGDriveConfig(store, gdCfg); err != nil {
			writeErr(w, http.StatusInternalServerError, "gagal menyimpan konfigurasi Google Drive", err)
			return
		}
		scheme := "http"
		if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
			scheme = "https"
		}
		redirectURI := fmt.Sprintf("%s://%s/api/v1/backups/gdrive/callback", scheme, r.Host)
		state := newGDriveState(redirectURI)
		authURL := backupdrv.GDriveAuthURL(gdCfg.ClientID, redirectURI, state)
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":           true,
			"auth_url":     authURL,
			"redirect_uri": redirectURI,
		})
	}))

	mux.HandleFunc("GET /api/v1/backups/gdrive/callback", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		code := strings.TrimSpace(r.URL.Query().Get("code"))
		state := strings.TrimSpace(r.URL.Query().Get("state"))
		errParam := strings.TrimSpace(r.URL.Query().Get("error"))
		if errParam != "" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = fmt.Fprintf(w, "<h3>Google Drive OAuth dibatalkan: %s</h3><p><a href='/'>Kembali ke NusaPanel</a></p>", html.EscapeString(errParam))
			return
		}
		redirectURI, ok := verifyGDriveState(state)
		if !ok || code == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "state atau code OAuth tidak valid / kedaluwarsa"})
			return
		}
		gdCfg := loadGDriveConfig(store)
		refreshToken, err := backupdrv.ExchangeGDriveCode(gdCfg.ClientID, gdCfg.ClientSecret, code, redirectURI)
		if err != nil {
			writeErr(w, http.StatusBadGateway, "gagal menukar token Google Drive", err)
			return
		}
		gdCfg.RefreshToken = refreshToken
		if err := saveGDriveConfig(store, gdCfg); err != nil {
			writeErr(w, http.StatusInternalServerError, "gagal menyimpan refresh token", err)
			return
		}
		u := auth.UserFromContext(r.Context())
		store.LogAudit(&u.ID, "backup.gdrive_connect", "connected", clientIP(r))
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = fmt.Fprint(w, `<!DOCTYPE html><html><body style="font-family:sans-serif;text-align:center;padding:60px;background:#f0fdf4;color:#065f46;"><h2>✅ Google Drive Terhubung ke NusaPanel!</h2><p>Tab ini akan tertutup otomatis atau Anda dapat kembali ke NusaPanel.</p><script>if(window.opener){window.opener.postMessage("nusapanel-gdrive-connected",window.location.origin);window.close();}else{setTimeout(()=>location.href="/",1500);}</script></body></html>`)
	}))

	mux.HandleFunc("POST /api/v1/backups/gdrive/disconnect", authMgr.RequirePerm("settings.edit", func(w http.ResponseWriter, r *http.Request) {
		gdCfg := loadGDriveConfig(store)
		gdCfg.RefreshToken = ""
		if err := saveGDriveConfig(store, gdCfg); err != nil {
			writeErr(w, http.StatusInternalServerError, "gagal memutus Google Drive", err)
			return
		}
		u := auth.UserFromContext(r.Context())
		store.LogAudit(&u.ID, "backup.gdrive_disconnect", "disconnected", clientIP(r))
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))

	adminerTarget, _ := url.Parse("http://127.0.0.1:18444")
	adminerProxy := httputil.NewSingleHostReverseProxy(adminerTarget)
	adminerProxy.ModifyResponse = func(resp *http.Response) error {
		resp.Header.Set("X-Frame-Options", "SAMEORIGIN")
		return nil
	}
	mux.HandleFunc("/adminer", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/adminer/", http.StatusMovedPermanently)
	})
	mux.HandleFunc("/adminer/", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		if err := agentClient.CallWithTimeout("adminer.ensure", nil, nil, 30*time.Second); err != nil {
			writeErr(w, http.StatusBadGateway, "Adminer belum siap (pastikan PHP 8.2+ terpasang)", err)
			return
		}
		http.StripPrefix("/adminer", adminerProxy).ServeHTTP(w, r)
	}))

	mux.Handle("/", webui.Handler())

	srv := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           securityHeaders(mux),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      5 * time.Minute,
		IdleTimeout:       120 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go startBackupScheduler(ctx, store, agentClient)
	go startIPUnbanWorker(ctx, store)

	go func() {
		certPath := filepath.Join(cfg.DataDir, "ssl", "panel.crt")
		keyPath := filepath.Join(cfg.DataDir, "ssl", "panel.key")
		_, errC := os.Stat(certPath)
		_, errK := os.Stat(keyPath)
		if errC == nil && errK == nil {
			slog.Info("panel-web listening (HTTPS/TLS)", "addr", cfg.ListenAddr, "socket", cfg.SocketPath)
			if err := srv.ListenAndServeTLS(certPath, keyPath); err != nil && !errors.Is(err, http.ErrServerClosed) {
				slog.Error("https server error", "err", err)
				os.Exit(1)
			}
			return
		}
		slog.Info("panel-web listening", "addr", cfg.ListenAddr, "socket", cfg.SocketPath)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("http server error", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "same-origin")
		if strings.HasPrefix(r.URL.Path, "/adminer") {
			w.Header().Set("X-Frame-Options", "SAMEORIGIN")
			w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; frame-ancestors 'self';")
		} else {
			w.Header().Set("X-Frame-Options", "DENY")
			w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; frame-src 'self';")
		}
		if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		next.ServeHTTP(w, r)
	})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeErr(w http.ResponseWriter, status int, publicMsg string, err error) {
	slog.Error(publicMsg, "err", err)
	writeJSON(w, status, map[string]any{"error": publicMsg})
}

func isPrivileged(u *db.User) bool {
	return u.Role == "superadmin"
}

var cfCIDRs = func() []*net.IPNet {
	raw := []string{
		"173.245.48.0/20", "103.21.244.0/22", "103.22.200.0/22", "103.31.4.0/22",
		"141.101.64.0/18", "108.162.192.0/18", "190.93.240.0/20", "188.114.96.0/20",
		"197.234.240.0/22", "198.41.128.0/17", "162.158.0.0/15", "104.16.0.0/13",
		"104.24.0.0/14", "172.64.0.0/13", "131.0.72.0/22",
	}
	nets := make([]*net.IPNet, 0, len(raw))
	for _, s := range raw {
		if _, n, err := net.ParseCIDR(s); err == nil {
			nets = append(nets, n)
		}
	}
	return nets
}()

func isCloudflareEdgeIP(ipStr string) bool {
	ip := net.ParseIP(strings.TrimSpace(ipStr))
	if ip == nil {
		return false
	}
	for _, n := range cfCIDRs {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if isCloudflareEdgeIP(host) {
		if cfIP := strings.TrimSpace(r.Header.Get("CF-Connecting-IP")); net.ParseIP(cfIP) != nil {
			return cfIP
		}
	}
	return host
}

type loginSecurityConfig struct {
	CaptchaMode string `json:"captcha_mode"`
	SiteKey     string `json:"site_key"`
	SecretKey   string `json:"secret_key"`
}

func loadLoginSecurity(store *db.Store) loginSecurityConfig {
	cfg := loginSecurityConfig{CaptchaMode: "off"}
	if raw, err := store.GetSetting("login_security"); err == nil && raw != "" {
		_ = json.Unmarshal([]byte(raw), &cfg)
	}
	if cfg.CaptchaMode == "" {
		cfg.CaptchaMode = "off"
	}
	return cfg
}

type challengeEntry struct {
	answerHash string
	expiresAt  time.Time
	attempts   int
}

var (
	captchaMu    sync.Mutex
	captchaStore = map[string]challengeEntry{}
	resetMu      sync.Mutex
	resetStore   = map[string]challengeEntry{}
)

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func randInt(max int64) int64 {
	n, err := rand.Int(rand.Reader, big.NewInt(max))
	if err != nil {
		return 1
	}
	return n.Int64()
}

func newBuiltinCaptcha() (string, string) {
	a := randInt(9) + 1
	b := randInt(9) + 1
	buf := make([]byte, 12)
	_, _ = rand.Read(buf)
	id := hex.EncodeToString(buf)
	ans := fmt.Sprintf("%d", a+b)

	captchaMu.Lock()
	now := time.Now()
	for k, v := range captchaStore {
		if now.After(v.expiresAt) {
			delete(captchaStore, k)
		}
	}
	captchaStore[id] = challengeEntry{
		answerHash: sha256Hex(ans),
		expiresAt:  now.Add(5 * time.Minute),
	}
	captchaMu.Unlock()
	return id, fmt.Sprintf("%d + %d = ?", a, b)
}

func verifyLoginCaptcha(ctx context.Context, cfg loginSecurityConfig, id, token, remoteIP string) bool {
	switch cfg.CaptchaMode {
	case "", "off":
		return true
	case "builtin":
		if id == "" || strings.TrimSpace(token) == "" {
			return false
		}
		captchaMu.Lock()
		ent, ok := captchaStore[id]
		if ok {
			delete(captchaStore, id)
		}
		captchaMu.Unlock()
		if !ok || time.Now().After(ent.expiresAt) {
			return false
		}
		return ent.answerHash == sha256Hex(strings.TrimSpace(token))
	case "turnstile", "recaptcha":
		if cfg.SecretKey == "" || strings.TrimSpace(token) == "" {
			return false
		}
		endpoint := "https://challenges.cloudflare.com/turnstile/v0/siteverify"
		if cfg.CaptchaMode == "recaptcha" {
			endpoint = "https://www.google.com/recaptcha/api/siteverify"
		}
		form := url.Values{}
		form.Set("secret", cfg.SecretKey)
		form.Set("response", strings.TrimSpace(token))
		if remoteIP != "" {
			form.Set("remoteip", remoteIP)
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
		if err != nil {
			return false
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		client := &http.Client{Timeout: 6 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			return false
		}
		defer resp.Body.Close()
		var out struct {
			Success bool `json:"success"`
		}
		if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&out); err != nil {
			return false
		}
		return out.Success
	default:
		return false
	}
}

func newResetCode(email string) string {
	code := fmt.Sprintf("%06d", randInt(1000000))
	key := strings.ToLower(strings.TrimSpace(email))
	resetMu.Lock()
	now := time.Now()
	for k, v := range resetStore {
		if now.After(v.expiresAt) {
			delete(resetStore, k)
		}
	}
	resetStore[key] = challengeEntry{
		answerHash: sha256Hex(code),
		expiresAt:  now.Add(15 * time.Minute),
	}
	resetMu.Unlock()
	return code
}

func verifyResetCode(email, code string) bool {
	key := strings.ToLower(strings.TrimSpace(email))
	resetMu.Lock()
	defer resetMu.Unlock()
	ent, ok := resetStore[key]
	if !ok {
		return false
	}
	if time.Now().After(ent.expiresAt) {
		delete(resetStore, key)
		return false
	}
	if ent.answerHash == sha256Hex(strings.TrimSpace(code)) {
		delete(resetStore, key)
		return true
	}
	ent.attempts++
	if ent.attempts >= 5 {
		delete(resetStore, key)
	} else {
		resetStore[key] = ent
	}
	return false
}

func generateStrongPassword(length int) string {
	const charset = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789!@#$%^&*"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[randInt(int64(len(charset)))]
	}
	return string(b)
}

var (
	gdriveStateMu    sync.Mutex
	gdriveStateStore = map[string]struct {
		redirectURI string
		expiresAt   time.Time
	}{}
)

func newGDriveState(redirectURI string) string {
	buf := make([]byte, 16)
	_, _ = rand.Read(buf)
	st := hex.EncodeToString(buf)
	gdriveStateMu.Lock()
	now := time.Now()
	for k, v := range gdriveStateStore {
		if now.After(v.expiresAt) {
			delete(gdriveStateStore, k)
		}
	}
	gdriveStateStore[st] = struct {
		redirectURI string
		expiresAt   time.Time
	}{redirectURI: redirectURI, expiresAt: now.Add(10 * time.Minute)}
	gdriveStateMu.Unlock()
	return st
}

func verifyGDriveState(st string) (string, bool) {
	gdriveStateMu.Lock()
	defer gdriveStateMu.Unlock()
	ent, ok := gdriveStateStore[st]
	if !ok {
		return "", false
	}
	delete(gdriveStateStore, st)
	if time.Now().After(ent.expiresAt) {
		return "", false
	}
	return ent.redirectURI, true
}

func loadGDriveConfig(store *db.Store) backupdrv.GDriveConfig {
	raw, err := store.GetSetting("gdrive_backup_config")
	if err != nil || raw == "" {
		return backupdrv.GDriveConfig{}
	}
	var cfg backupdrv.GDriveConfig
	_ = json.Unmarshal([]byte(raw), &cfg)
	return cfg
}

func saveGDriveConfig(store *db.Store, cfg backupdrv.GDriveConfig) error {
	b, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	return store.SetSetting("gdrive_backup_config", string(b))
}

func runBackupJob(store *db.Store, agentClient *ipc.Client, site *db.Website, ownerUser, scope, destination, dbName, dbEngine string) (*db.BackupRecord, error) {
	var res struct {
		ArchivePath string `json:"archive_path"`
		FileName    string `json:"file_name"`
		SizeBytes   int64  `json:"size_bytes"`
	}
	err := agentClient.CallWithTimeout("backup.create", map[string]any{
		"domain":    site.Domain,
		"user":      ownerUser,
		"scope":     scope,
		"db_name":   dbName,
		"db_engine": dbEngine,
	}, &res, 10*time.Minute)
	if err != nil {
		return nil, err
	}

	localPath := res.ArchivePath
	gdriveFileID := ""
	if destination == "gdrive" || destination == "both" {
		gdCfg := loadGDriveConfig(store)
		if gdCfg.RefreshToken == "" {
			if destination == "gdrive" {
				_ = agentClient.Call("backup.delete_file", map[string]any{"archive_path": res.ArchivePath}, nil)
			}
			return nil, errors.New("google drive belum terhubung")
		}
		fileID, err := backupdrv.UploadToGDrive(gdCfg, site.Domain, res.ArchivePath)
		if err != nil {
			if destination == "gdrive" {
				_ = agentClient.Call("backup.delete_file", map[string]any{"archive_path": res.ArchivePath}, nil)
				return nil, err
			}
			// destination == "both": keep local backup record so it isn't lost
			_, _ = store.CreateBackupRecord(db.BackupRecord{
				UserID:      site.UserID,
				Domain:      site.Domain,
				Scope:       scope,
				Destination: "local",
				FilePath:    localPath,
				SizeBytes:   res.SizeBytes,
				DBName:      dbName,
				DBEngine:    dbEngine,
				Status:      "local_only",
			})
			return nil, fmt.Errorf("backup lokal tersimpan, tetapi upload Google Drive gagal: %w", err)
		}
		gdriveFileID = fileID
		if destination == "gdrive" {
			_ = agentClient.Call("backup.delete_file", map[string]any{"archive_path": res.ArchivePath}, nil)
			localPath = ""
		}
	}

	return store.CreateBackupRecord(db.BackupRecord{
		UserID:       site.UserID,
		Domain:       site.Domain,
		Scope:        scope,
		Destination:  destination,
		FilePath:     localPath,
		GDriveFileID: gdriveFileID,
		SizeBytes:    res.SizeBytes,
		DBName:       dbName,
		DBEngine:     dbEngine,
		Status:       "completed",
	})
}

func pruneBackups(store *db.Store, agentClient *ipc.Client, domain string, keepLocal, keepCloud int) {
	list, err := store.ListBackups(0, true, domain)
	if err != nil {
		return
	}
	gdCfg := loadGDriveConfig(store)
	localCount := 0
	cloudCount := 0
	for _, b := range list {
		if b.FilePath != "" {
			localCount++
			if keepLocal > 0 && localCount > keepLocal {
				_ = agentClient.Call("backup.delete_file", map[string]any{"archive_path": b.FilePath}, nil)
				if b.GDriveFileID == "" {
					_ = store.DeleteBackupRecord(b.ID)
					continue
				}
			}
		}
		if b.GDriveFileID != "" {
			cloudCount++
			if keepCloud > 0 && cloudCount > keepCloud && gdCfg.RefreshToken != "" {
				_ = backupdrv.DeleteFromGDrive(gdCfg, b.GDriveFileID)
				if b.FilePath == "" {
					_ = store.DeleteBackupRecord(b.ID)
				}
			}
		}
	}
}

func startBackupScheduler(ctx context.Context, store *db.Store, agentClient *ipc.Client) {
	ticker := time.NewTicker(15 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			schedules, err := store.ListBackupSchedules(0, true)
			if err != nil {
				continue
			}
			now := time.Now()
			for _, sc := range schedules {
				if !sc.Enabled {
					continue
				}
				var interval time.Duration
				switch sc.Frequency {
				case "hourly":
					interval = time.Hour
				case "weekly":
					interval = 7 * 24 * time.Hour
				default:
					interval = 24 * time.Hour
				}
				if sc.LastRunAt != nil && now.Sub(*sc.LastRunAt) < interval {
					continue
				}
				site, err := store.GetWebsiteForUser(sc.Domain, 0, true)
				if err != nil {
					continue
				}
				ownerUser, err := store.GetUsernameByID(site.UserID)
				if err != nil || ownerUser == "" {
					ownerUser = "admin"
				}
				dbName, dbEngine := "", ""
				if sc.Scope != "files" {
					dbs, _ := store.ListDatabaseRecords(site.UserID, false)
					if len(dbs) > 0 {
						domKey := strings.ReplaceAll(strings.Split(site.Domain, ".")[0], "-", "_")
						dbName = dbs[0].DBName
						dbEngine = dbs[0].Engine
						for _, d := range dbs {
							if strings.Contains(strings.ToLower(d.DBName), strings.ToLower(domKey)) {
								dbName = d.DBName
								dbEngine = d.Engine
								break
							}
						}
					}
				}
				if _, err := runBackupJob(store, agentClient, site, ownerUser, sc.Scope, sc.Destination, dbName, dbEngine); err == nil {
					store.MarkBackupScheduleRun(sc.Domain)
					pruneBackups(store, agentClient, sc.Domain, sc.KeepLocal, sc.KeepCloud)
				} else {
					slog.Warn("scheduled backup failed", "domain", sc.Domain, "err", err)
				}
			}
		}
	}
}

func resolveFileTarget(store *db.Store, u *db.User, domain, relPath string) (string, string, bool) {
	domain = strings.TrimSpace(domain)
	if domain == "" {
		return u.Username, relPath, true
	}
	site, err := store.GetWebsiteForUser(domain, u.ID, isPrivileged(u))
	if err != nil {
		return "", "", false
	}
	ownerUser, err := store.GetUsernameByID(site.UserID)
	if err != nil || ownerUser == "" {
		ownerUser = u.Username
	}
	cleanSub := strings.TrimLeft(filepath.ToSlash(filepath.Clean("/"+relPath)), "/")
	if cleanSub == "" || cleanSub == "." {
		return ownerUser, site.Domain, true
	}
	return ownerUser, site.Domain + "/" + cleanSub, true
}

var (
	loginFailMu    sync.Mutex
	loginFailStore = map[string]struct {
		count     int
		expiresAt time.Time
	}{}
)

func recordLoginFailure(store *db.Store, ip, target string) {
	if ip == "" {
		return
	}
	if target == "" {
		target = "(kosong)"
	}
	store.LogAudit(nil, "auth.login_failed", target, ip)
	if store.IsIPWhitelisted(ip) {
		return
	}
	loginFailMu.Lock()
	now := time.Now()
	for k, v := range loginFailStore {
		if now.After(v.expiresAt) {
			delete(loginFailStore, k)
		}
	}
	ent := loginFailStore[ip]
	if now.After(ent.expiresAt) {
		ent.count = 0
	}
	ent.count++
	ent.expiresAt = now.Add(15 * time.Minute)
	if ent.count >= 3 {
		delete(loginFailStore, ip)
		loginFailMu.Unlock()
		_ = store.BanIP(ip, "Auto-Ban: gagal login 3x berturut-turut", 3, 2*time.Hour, false)
		store.LogAudit(nil, "auth.login_banned", "Auto-Ban 2 jam (target: "+target+")", ip)
		return
	}
	loginFailStore[ip] = ent
	loginFailMu.Unlock()
}

func clearLoginFailure(ip string) {
	loginFailMu.Lock()
	delete(loginFailStore, ip)
	loginFailMu.Unlock()
}

func startIPUnbanWorker(ctx context.Context, store *db.Store) {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if n := store.CleanupExpiredBans(); n > 0 {
				slog.Info("auto-unbanned expired IP entries", "count", n)
			}
		}
	}
}

func isValidIPOrCIDR(raw string) bool {
	s := strings.TrimSpace(raw)
	if s == "" {
		return false
	}
	if net.ParseIP(s) != nil {
		return true
	}
	_, _, err := net.ParseCIDR(s)
	return err == nil
}

type geoIPConfig struct {
	Enabled   bool     `json:"enabled"`
	Mode      string   `json:"mode"` // "whitelist" | "blacklist"
	Countries []string `json:"countries"`
}

func loadGeoIPConfig(store *db.Store) geoIPConfig {
	raw, err := store.GetSetting("geoip_config")
	if err != nil || raw == "" {
		return geoIPConfig{Enabled: false, Mode: "whitelist", Countries: []string{"ID", "SG", "MY"}}
	}
	var cfg geoIPConfig
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return geoIPConfig{Enabled: false, Mode: "whitelist", Countries: []string{"ID", "SG", "MY"}}
	}
	if cfg.Mode != "whitelist" && cfg.Mode != "blacklist" {
		cfg.Mode = "whitelist"
	}
	return cfg
}

func saveGeoIPConfig(store *db.Store, cfg geoIPConfig) error {
	b, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	return store.SetSetting("geoip_config", string(b))
}

func isCountryBlocked(cfg geoIPConfig, country string) bool {
	if !cfg.Enabled || country == "" || country == "LOCAL" {
		return false
	}
	inList := false
	for _, c := range cfg.Countries {
		if strings.EqualFold(c, country) {
			inList = true
			break
		}
	}
	if cfg.Mode == "blacklist" {
		return inList
	}
	return !inList
}

type aiSecurityConfig struct {
	Provider  string `json:"provider"` // "openrouter" | "cloudflare"
	APIKey    string `json:"api_key"`
	AccountID string `json:"account_id"`
	Model     string `json:"model"`
}

func loadAISecurityConfig(store *db.Store) aiSecurityConfig {
	raw, err := store.GetSetting("ai_security_config")
	if err != nil || raw == "" {
		return aiSecurityConfig{Provider: "openrouter", Model: "meta-llama/llama-3.3-70b-instruct:free"}
	}
	var cfg aiSecurityConfig
	_ = json.Unmarshal([]byte(raw), &cfg)
	if cfg.Provider == "" {
		cfg.Provider = "openrouter"
	}
	if cfg.Model == "" {
		cfg.Model = "meta-llama/llama-3.3-70b-instruct:free"
	}
	return cfg
}

func saveAISecurityConfig(store *db.Store, cfg aiSecurityConfig) error {
	b, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	return store.SetSetting("ai_security_config", string(b))
}

func runAISecurityAnalysis(ctx context.Context, cfg aiSecurityConfig, summary string) (string, error) {
	systemPrompt := `Anda adalah analis keamanan server Linux & Web Control Panel. Analisa ringkasan log serangan berikut dalam Bahasa Indonesia. Jawab HANYA dengan JSON valid (tanpa markdown) mengikuti struktur persis ini:
{"summary":"ringkasan singkat 2 kalimat","rows":[{"ip":"1.2.3.4","country":"CN","count":5,"method":"Brute-force login","risk":"Tinggi","action":"Blokir IP/CIDR"}],"recommendations":["langkah mitigasi 1","langkah mitigasi 2","langkah mitigasi 3"]}`

	client := &http.Client{Timeout: 45 * time.Second}
	if cfg.Provider == "cloudflare" {
		if cfg.AccountID == "" {
			return "", errors.New("Cloudflare Account ID wajib diisi")
		}
		endpoint := fmt.Sprintf("https://api.cloudflare.com/client/v4/accounts/%s/ai/run/%s", url.PathEscape(cfg.AccountID), cfg.Model)
		payload, _ := json.Marshal(map[string]any{
			"max_tokens": 1200,
			"messages": []map[string]string{
				{"role": "system", "content": systemPrompt},
				{"role": "user", "content": summary},
			},
		})
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(string(payload)))
		if err != nil {
			return "", err
		}
		req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
		req.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			return "", err
		}
		defer resp.Body.Close()
		var out struct {
			Success bool `json:"success"`
			Result  struct {
				Response json.RawMessage `json:"response"`
			} `json:"result"`
			Errors []struct {
				Message string `json:"message"`
			} `json:"errors"`
		}
		if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&out); err != nil {
			return "", err
		}
		if !out.Success || len(out.Result.Response) == 0 {
			if len(out.Errors) > 0 {
				return "", errors.New(out.Errors[0].Message)
			}
			return "", fmt.Errorf("cloudflare AI HTTP %d", resp.StatusCode)
		}
		var strResp string
		if err := json.Unmarshal(out.Result.Response, &strResp); err == nil {
			return strResp, nil
		}
		return string(out.Result.Response), nil
	}

	// OpenRouter (supports both :free and paid models)
	payload, _ := json.Marshal(map[string]any{
		"model":      cfg.Model,
		"max_tokens": 1200,
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": summary},
		},
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://openrouter.ai/api/v1/chat/completions", strings.NewReader(string(payload)))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("HTTP-Referer", "https://github.com/usman82/nusapanel")
	req.Header.Set("X-Title", "NusaPanel Security Advisor")
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&out); err != nil {
		return "", err
	}
	if out.Error != nil && out.Error.Message != "" {
		return "", errors.New(out.Error.Message)
	}
	if len(out.Choices) == 0 || out.Choices[0].Message.Content == "" {
		return "", fmt.Errorf("openrouter HTTP %d: empty response", resp.StatusCode)
	}
	return out.Choices[0].Message.Content, nil
}

type aiAnalysisRow struct {
	IP      string `json:"ip"`
	Country string `json:"country"`
	Count   int    `json:"count"`
	Method  string `json:"method"`
	Risk    string `json:"risk"`
	Action  string `json:"action"`
}

type aiAnalysisStructured struct {
	Summary         string          `json:"summary"`
	Rows            []aiAnalysisRow `json:"rows"`
	Recommendations []string        `json:"recommendations"`
}

func parseAISecurityJSON(raw string) *aiAnalysisStructured {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	s = strings.TrimSpace(s)
	if start := strings.Index(s, "{"); start >= 0 {
		if end := strings.LastIndex(s, "}"); end > start {
			s = s[start : end+1]
		}
	}
	var parsed aiAnalysisStructured
	if err := json.Unmarshal([]byte(s), &parsed); err != nil {
		return nil
	}
	if parsed.Rows == nil {
		parsed.Rows = []aiAnalysisRow{}
	}
	if parsed.Recommendations == nil {
		parsed.Recommendations = []string{}
	}
	return &parsed
}
