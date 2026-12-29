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
	"strings"
	"sync"
	"syscall"
	"time"

	"webpanel/internal/auth"
	"webpanel/internal/config"
	"webpanel/internal/db"
	"webpanel/internal/driver/filedrv"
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
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "invalid credentials"})
			return
		}
		if !auth.CheckPassword(u.PasswordHash, req.Password) || u.Status != "active" {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "invalid credentials"})
			return
		}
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

	mux.HandleFunc("POST /api/v1/websites", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Domain         string `json:"domain"`
			Engine         string `json:"engine"`
			RuntimeType    string `json:"runtime_type"`
			RuntimeVersion string `json:"runtime_version"`
			ProxyPort      int    `json:"proxy_port"`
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
		if existing, _ := store.GetWebsiteForUser(req.Domain, u.ID, true); existing != nil {
			writeJSON(w, http.StatusConflict, map[string]any{"error": "domain already registered"})
			return
		}
		var agentRes map[string]any
		err := agentClient.Call("vhost.create", ipc.CreateVhostParams{
			Domain:         req.Domain,
			User:           u.Username,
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
		site, err := store.CreateWebsite(u.ID, req.Domain, docRoot, req.Engine, req.RuntimeType, req.RuntimeVersion)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "failed to save website", err)
			return
		}
		store.LogAudit(&u.ID, "website.create", req.Domain, clientIP(r))
		writeJSON(w, http.StatusCreated, map[string]any{"website": site})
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
		if _, err := store.GetWebsiteByIDForUser(req.WebsiteID, u.ID, isPrivileged(u)); err != nil {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": "website not owned by user"})
			return
		}
		baseWeb := filepath.Join("/home", u.Username, "web")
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
			"user":       u.Username,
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
		if err := store.DeleteFirewallRule(req.ID); err != nil {
			writeErr(w, http.StatusInternalServerError, "database error", err)
			return
		}
		u := auth.UserFromContext(r.Context())
		store.LogAudit(&u.ID, "firewall.delete_rule", fmt.Sprintf("%d", req.ID), clientIP(r))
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
		var res map[string]any
		if err := agentClient.Call("file.list", map[string]any{"user": u.Username, "rel_path": r.URL.Query().Get("path")}, &res); err != nil {
			writeErr(w, http.StatusBadGateway, "failed to list directory", err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	}))

	mux.HandleFunc("GET /api/v1/files/read", authMgr.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		u := auth.UserFromContext(r.Context())
		var res map[string]any
		if err := agentClient.Call("file.read", map[string]any{"user": u.Username, "rel_path": r.URL.Query().Get("path")}, &res); err != nil {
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
		relPath := filepath.Join(r.FormValue("dir"), filepath.Base(hdr.Filename))
		u := auth.UserFromContext(r.Context())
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
		if err := agentClient.Call("file.extract", map[string]any{"user": u.Username, "zip_rel": req.ZipRel, "dest_rel": req.DestRel}, nil); err != nil {
			writeErr(w, http.StatusBadGateway, "extract failed", err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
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

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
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
	ent, ok := resetStore[key]
	if ok && time.Now().Before(ent.expiresAt) && ent.answerHash == sha256Hex(strings.TrimSpace(code)) {
		delete(resetStore, key)
		resetMu.Unlock()
		return true
	}
	resetMu.Unlock()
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
