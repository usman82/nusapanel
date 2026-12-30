package agent

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html/template"
	"net"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"webpanel/internal/driver/appdrv"
	"webpanel/internal/driver/backupdrv"
	"webpanel/internal/driver/dbdrv"
	"webpanel/internal/driver/dnsdrv"
	"webpanel/internal/driver/filedrv"
	"webpanel/internal/driver/ftpdrv"
	"webpanel/internal/driver/fwdrv"
	"webpanel/internal/driver/osdrv"
	"webpanel/internal/driver/phpdrv"
	"webpanel/internal/driver/ssldrv"
	"webpanel/internal/driver/webdrv"
	"webpanel/internal/ipc"
)

type Router struct {
	osInfo  osdrv.Info
	phpMgr  *phpdrv.Manager
	appMgr  *appdrv.Manager
	nginx   *webdrv.NginxDriver
	apache  *webdrv.ApacheDriver
	maria   *dbdrv.MariaDBDriver
	pg      *dbdrv.PostgresDriver
	sqliteU *dbdrv.SQLiteUserDriver
	fwd     *fwdrv.FirewallDDriver
	csf     *fwdrv.CSFDriver
	pdns    *dnsdrv.PowerDNSDriver
}

func NewRouter() *Router {
	info := osdrv.Detect()
	isDebian := info.ID == "ubuntu"

	nginxConf := "/etc/nginx/conf.d"
	nginxEnabled := ""
	apacheConf := "/etc/httpd/conf.d"
	apacheSvc := "httpd"
	if isDebian {
		nginxConf = "/etc/nginx/sites-available"
		nginxEnabled = "/etc/nginx/sites-enabled"
		apacheConf = "/etc/apache2/sites-available"
		apacheSvc = "apache2"
	}

	return &Router{
		osInfo:  info,
		phpMgr:  phpdrv.NewManager(info.ID),
		appMgr:  appdrv.NewManager(),
		nginx:   webdrv.NewNginxDriver(nginxConf, nginxEnabled),
		apache:  webdrv.NewApacheDriver(apacheConf, apacheSvc, isDebian),
		maria:   dbdrv.NewMariaDBDriver(),
		pg:      dbdrv.NewPostgresDriver(),
		sqliteU: dbdrv.NewSQLiteUserDriver(),
		fwd:     fwdrv.NewFirewallDDriver(),
		csf:     fwdrv.NewCSFDriver(),
		pdns:    dnsdrv.NewPowerDNSDriver(),
	}
}

func (r *Router) Dispatch(req ipc.Request) ipc.Response {
	switch req.Method {
	case "system.info":
		hostname, _ := os.Hostname()
		memTotalMB, memUsedMB := readMemInfo()
		diskTotalGB, diskFreeGB := readDiskInfo("/")
		uptimeSec := readUptime()
		var memPct, diskPct float64
		if memTotalMB > 0 {
			memPct = float64(memUsedMB) / float64(memTotalMB) * 100
		}
		if diskTotalGB > 0 {
			diskPct = float64(diskTotalGB-diskFreeGB) / float64(diskTotalGB) * 100
		}
		res := ipc.SystemInfoResult{
			OS:          r.osInfo.ID,
			OSVersion:   r.osInfo.Version,
			Arch:        runtime.GOARCH,
			Hostname:    hostname,
			CPUCores:    runtime.NumCPU(),
			MemTotalMB:  memTotalMB,
			MemUsedMB:   memUsedMB,
			DiskTotalGB: diskTotalGB,
			DiskFreeGB:  diskFreeGB,
			UptimeSec:   uptimeSec,
			MemPercent:  memPct,
			DiskPercent: diskPct,
		}
		b, _ := json.Marshal(res)
		return ipc.Response{ID: req.ID, OK: true, Result: b}

	case "system.timezone_get":
		tz, ntpOn, nowStr := readSystemTimezone()
		b, _ := json.Marshal(map[string]any{
			"timezone":    tz,
			"ntp":         ntpOn,
			"server_time": nowStr,
		})
		return ipc.Response{ID: req.ID, OK: true, Result: b}

	case "system.timezone_set":
		var p struct {
			Timezone string `json:"timezone"`
			NTP      *bool  `json:"ntp"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		tz := strings.TrimSpace(p.Timezone)
		if !isValidTimezoneName(tz) {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid timezone format"}
		}
		zoneFile := filepath.Join("/usr/share/zoneinfo", filepath.FromSlash(tz))
		if st, err := os.Stat(zoneFile); err != nil || st.IsDir() {
			return ipc.Response{ID: req.ID, OK: false, Error: "timezone not found in /usr/share/zoneinfo"}
		}
		if out, err := exec.Command("timedatectl", "set-timezone", tz).CombinedOutput(); err != nil {
			// Fallback for containers/WSL without systemd-timedated
			_ = os.Remove("/etc/localtime")
			if linkErr := os.Symlink(zoneFile, "/etc/localtime"); linkErr != nil {
				return ipc.Response{ID: req.ID, OK: false, Error: fmt.Sprintf("failed to set timezone: %v (%s)", err, strings.TrimSpace(string(out))) }
			}
			_ = os.WriteFile("/etc/timezone", []byte(tz+"\n"), 0644)
		}
		if p.NTP != nil {
			ntpVal := "false"
			if *p.NTP {
				ntpVal = "true"
			}
			_, _ = exec.Command("timedatectl", "set-ntp", ntpVal).CombinedOutput()
		}
		_ = os.Setenv("TZ", tz)
		if loc, err := time.LoadLocation(tz); err == nil {
			time.Local = loc
		}
		curTZ, ntpOn, nowStr := readSystemTimezone()
		b, _ := json.Marshal(map[string]any{
			"timezone":    curTZ,
			"ntp":         ntpOn,
			"server_time": nowStr,
		})
		return ipc.Response{ID: req.ID, OK: true, Result: b}

	case "php.versions":
		vers := r.phpMgr.InstalledVersions()
		b, _ := json.Marshal(map[string]any{"versions": vers})
		return ipc.Response{ID: req.ID, OK: true, Result: b}

	case "php.config_get":
		var p struct {
			Version string `json:"version"`
		}
		_ = json.Unmarshal(req.Params, &p)
		if p.Version == "" {
			p.Version = "8.3"
		}
		if !phpdrv.IsValidVersion(p.Version) {
			return ipc.Response{ID: req.ID, OK: false, Error: "unsupported php version"}
		}
		cfg := r.phpMgr.GetConfig(p.Version)
		b, _ := json.Marshal(cfg)
		return ipc.Response{ID: req.ID, OK: true, Result: b}

	case "php.config_set":
		var cfg phpdrv.PHPConfig
		if err := json.Unmarshal(req.Params, &cfg); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		if err := r.phpMgr.SaveConfig(cfg); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		if cfg.PostMaxSize != "" {
			_ = os.WriteFile("/etc/nginx/conf.d/99-nusapanel-upload.conf", []byte("client_max_body_size "+cfg.PostMaxSize+";\n"), 0o644)
			if err := r.nginx.TestConfig(); err == nil {
				_ = r.nginx.Reload()
			}
		}
		_ = r.phpMgr.Reload(cfg.Version)
		return ipc.Response{ID: req.ID, OK: true}

	case "php.ext_list":
		var p struct {
			Version string `json:"version"`
		}
		_ = json.Unmarshal(req.Params, &p)
		if p.Version == "" {
			p.Version = "8.3"
		}
		if !phpdrv.IsValidVersion(p.Version) {
			return ipc.Response{ID: req.ID, OK: false, Error: "unsupported php version"}
		}
		exts, err := osdrv.ListPHPExtensions(r.osInfo.ID, p.Version)
		if err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		b, _ := json.Marshal(map[string]any{"version": p.Version, "extensions": exts})
		return ipc.Response{ID: req.ID, OK: true, Result: b}

	case "php.ext_install":
		var p struct {
			Version string `json:"version"`
			Ext     string `json:"ext"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		if !phpdrv.IsValidVersion(p.Version) {
			return ipc.Response{ID: req.ID, OK: false, Error: "unsupported php version"}
		}
		msg, err := osdrv.InstallPHPExtension(r.osInfo.ID, p.Version, p.Ext)
		if err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		_ = r.phpMgr.Reload(p.Version)
		b, _ := json.Marshal(map[string]any{"message": msg})
		return ipc.Response{ID: req.ID, OK: true, Result: b}

	case "php.ext_remove":
		var p struct {
			Version string `json:"version"`
			Ext     string `json:"ext"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		if !phpdrv.IsValidVersion(p.Version) {
			return ipc.Response{ID: req.ID, OK: false, Error: "unsupported php version"}
		}
		msg, err := osdrv.RemovePHPExtension(r.osInfo.ID, p.Version, p.Ext)
		if err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		_ = r.phpMgr.Reload(p.Version)
		b, _ := json.Marshal(map[string]any{"message": msg})
		return ipc.Response{ID: req.ID, OK: true, Result: b}

	case "service.list":
		type svcInfo struct {
			ID        string `json:"id"`
			Label     string `json:"label"`
			Installed bool   `json:"installed"`
			Active    bool   `json:"active"`
		}
		apacheUnit := "httpd"
		redisUnit := "redis"
		if r.osInfo.ID == "ubuntu" {
			apacheUnit = "apache2"
			redisUnit = "redis-server"
		}
		candidates := []struct {
			id    string
			label string
			bin   string
		}{
			{"nginx", "Nginx Web Server", "nginx"},
			{apacheUnit, "Apache Web Server", "apachectl"},
			{"mariadb", "MariaDB Database", "mariadbd"},
			{"postgresql", "PostgreSQL Database", "psql"},
			{redisUnit, "Redis Cache Server", "redis-server"},
			{"pdns", "PowerDNS Server", "pdnsutil"},
			{"pure-ftpd", "Pure-FTPd Server", "pure-pw"},
			{"firewalld", "FirewallD", "firewall-cmd"},
		}
		var outList []svcInfo
		for _, c := range candidates {
			_, err := exec.LookPath(c.bin)
			installed := err == nil
			active := false
			if installed {
				st, _ := exec.Command("systemctl", "is-active", c.id).Output()
				active = strings.TrimSpace(string(st)) == "active"
			}
			outList = append(outList, svcInfo{
				ID:        c.id,
				Label:     c.label,
				Installed: installed,
				Active:    active,
			})
		}
		b, _ := json.Marshal(map[string]any{"services": outList})
		return ipc.Response{ID: req.ID, OK: true, Result: b}

	case "service.control":
		var p struct {
			Service string `json:"service"`
			Action  string `json:"action"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		switch p.Service {
		case "nginx", "apache2", "httpd", "mariadb", "postgresql", "redis-server", "redis", "pdns", "pure-ftpd", "firewalld":
		default:
			return ipc.Response{ID: req.ID, OK: false, Error: "unsupported service"}
		}
		switch p.Action {
		case "start", "stop", "restart", "reload":
		default:
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid action"}
		}
		if out, err := exec.Command("systemctl", p.Action, p.Service).CombinedOutput(); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: fmt.Sprintf("systemctl %s %s: %s", p.Action, p.Service, string(out))}
		}
		return ipc.Response{ID: req.ID, OK: true}

	case "module.install":
		var p struct {
			Module string `json:"module"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		msg, err := osdrv.InstallModule(r.osInfo.ID, p.Module)
		if err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: fmt.Sprintf("%v: %s", err, msg)}
		}
		b, _ := json.Marshal(map[string]any{"message": msg})
		return ipc.Response{ID: req.ID, OK: true, Result: b}

	case "system.upgrade":
		msg, err := osdrv.UpgradeSystem(r.osInfo.ID)
		if err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: fmt.Sprintf("%v: %s", err, msg)}
		}
		b, _ := json.Marshal(map[string]any{"message": msg})
		return ipc.Response{ID: req.ID, OK: true, Result: b}

	case "system.self_update":
		var p struct {
			Repo string `json:"repo"`
			Tag  string `json:"tag"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		msg, err := osdrv.SelfUpdatePanel(p.Repo, p.Tag)
		if err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		b, _ := json.Marshal(map[string]any{"message": msg})
		return ipc.Response{ID: req.ID, OK: true, Result: b}

	case "adminer.ensure":
		if _, err := os.Stat("/opt/webpanel/adminer/index.php"); err != nil {
			if _, err := osdrv.InstallModule(r.osInfo.ID, "adminer"); err != nil {
				return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
			}
		}
		_ = os.WriteFile("/opt/webpanel/adminer/adminer.css", []byte(nusaAdminerCSS), 0o644)
		if conn, err := net.DialTimeout("tcp", "127.0.0.1:18444", 300*time.Millisecond); err == nil {
			_ = conn.Close()
			return ipc.Response{ID: req.ID, OK: true}
		}
		phpBin := ""
		for _, cand := range []string{"php8.3", "php8.2", "php8.4", "php", "/opt/remi/php83/root/usr/bin/php", "/opt/remi/php82/root/usr/bin/php", "/opt/remi/php84/root/usr/bin/php"} {
			if p, err := exec.LookPath(cand); err == nil {
				phpBin = p
				break
			}
		}
		if phpBin == "" {
			return ipc.Response{ID: req.ID, OK: false, Error: "PHP CLI tidak ditemukan untuk menjalankan Adminer (install PHP 8.2+ dulu)"}
		}
		cmd := exec.Command(phpBin, "-S", "127.0.0.1:18444", "-t", "/opt/webpanel/adminer")
		for _, unprivUser := range []string{"www-data", "apache", "paneluser", "nobody"} {
			if u, err := user.Lookup(unprivUser); err == nil {
				uid, uerr := strconv.ParseUint(u.Uid, 10, 32)
				gid, gerr := strconv.ParseUint(u.Gid, 10, 32)
				if uerr == nil && gerr == nil && uid != 0 {
					cmd.SysProcAttr = &syscall.SysProcAttr{
						Credential: &syscall.Credential{Uid: uint32(uid), Gid: uint32(gid)},
					}
					break
				}
			}
		}
		if err := cmd.Start(); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		go func() { _ = cmd.Wait() }()
		time.Sleep(350 * time.Millisecond)
		return ipc.Response{ID: req.ID, OK: true}

	case "vhost.create":
		var p ipc.CreateVhostParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		if err := ipc.ValidateDomain(p.Domain); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		if err := ipc.ValidateUsername(p.User); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}

		docRoot := filepath.Join("/home", p.User, "web", p.Domain, "public_html")
		if err := os.MkdirAll(docRoot, 0o755); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: fmt.Sprintf("mkdir docroot: %v", err)}
		}
		fixDocRootPerms(r.osInfo.ID, docRoot)

		spec := webdrv.VhostSpec{
			Domain:         p.Domain,
			User:           p.User,
			DocRoot:        docRoot,
			Engine:         webdrv.Engine(p.Engine),
			Runtime:        webdrv.Runtime(p.Runtime),
			RuntimeVersion: p.RuntimeVersion,
			ProxyPort:      p.ProxyPort,
		}

		if spec.Runtime == webdrv.RuntimePHP {
			ver := p.RuntimeVersion
			if ver == "" {
				ver = "8.2"
			}
			sock := r.phpMgr.SocketPath(p.Domain, ver)
			spec.PHPSocketPath = sock
			if err := r.phpMgr.EnsurePool(phpdrv.PoolSpec{
				Domain:     p.Domain,
				User:       p.User,
				Version:    ver,
				SocketPath: sock,
			}); err != nil {
				return ipc.Response{ID: req.ID, OK: false, Error: fmt.Sprintf("php pool: %v", err)}
			}
			_ = r.phpMgr.Reload(ver)
		}

		var drv webdrv.WebEngineDriver
		switch spec.Engine {
		case webdrv.EngineApache:
			drv = r.apache
		default:
			drv = r.nginx
		}

		if err := drv.CreateVhost(spec); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		if err := drv.TestConfig(); err != nil {
			_ = drv.DeleteVhost(p.Domain)
			return ipc.Response{ID: req.ID, OK: false, Error: fmt.Sprintf("vhost config test failed (rolled back): %v", err)}
		}
		ensureDefaultIndex(docRoot, p.Domain, string(drv.Name()))
		_ = drv.Reload()

		b, _ := json.Marshal(map[string]any{
			"domain":   p.Domain,
			"doc_root": docRoot,
			"engine":   drv.Name(),
		})
		return ipc.Response{ID: req.ID, OK: true, Result: b}

	case "ssl.issue":
		var p struct {
			Domain    string `json:"domain"`
			Webroot   string `json:"webroot"`
			Email     string `json:"email"`
			AutoRenew bool   `json:"auto_renew"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		if err := ipc.ValidateDomain(p.Domain); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		safeWebroot, err := filedrv.SafeJoin("/home", strings.TrimPrefix(filepath.Clean(p.Webroot), "/home"))
		if err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid webroot"}
		}
		if err := ssldrv.EnsureCertbot(r.osInfo.ID); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		paths, err := ssldrv.IssueLetsEncrypt(p.Domain, safeWebroot, p.Email)
		if err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		if p.AutoRenew {
			_ = ssldrv.EnsureAutoRenew()
		}
		b, _ := json.Marshal(paths)
		return ipc.Response{ID: req.ID, OK: true, Result: b}

	case "vhost.enable_ssl":
		var p struct {
			Domain         string `json:"domain"`
			User           string `json:"user"`
			Engine         string `json:"engine"`
			Runtime        string `json:"runtime"`
			RuntimeVersion string `json:"runtime_version"`
			ProxyPort      int    `json:"proxy_port"`
			CertPath       string `json:"cert_path"`
			KeyPath        string `json:"key_path"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		if err := ipc.ValidateDomain(p.Domain); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		if err := ipc.ValidateUsername(p.User); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		docRoot := filepath.Join("/home", p.User, "web", p.Domain, "public_html")
		spec := webdrv.VhostSpec{
			Domain:         p.Domain,
			User:           p.User,
			DocRoot:        docRoot,
			Engine:         webdrv.Engine(p.Engine),
			Runtime:        webdrv.Runtime(p.Runtime),
			RuntimeVersion: p.RuntimeVersion,
			ProxyPort:      p.ProxyPort,
			SSLEnabled:     true,
			SSLCertPath:    p.CertPath,
			SSLKeyPath:     p.KeyPath,
		}
		if spec.Runtime == webdrv.RuntimePHP {
			ver := p.RuntimeVersion
			if ver == "" {
				ver = "8.3"
			}
			spec.PHPSocketPath = r.phpMgr.SocketPath(p.Domain, ver)
		}
		var drv webdrv.WebEngineDriver
		switch spec.Engine {
		case webdrv.EngineApache:
			drv = r.apache
		default:
			drv = r.nginx
		}
		if err := drv.CreateVhost(spec); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		if err := drv.TestConfig(); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: fmt.Sprintf("ssl vhost config test failed: %v", err)}
		}
		_ = drv.Reload()
		return ipc.Response{ID: req.ID, OK: true}

	case "vhost.set_docroot":
		var p struct {
			Domain string `json:"domain"`
			User   string `json:"user"`
			Engine string `json:"engine"`
			Mode   string `json:"mode"` // "standard" | "laravel"
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		if err := ipc.ValidateDomain(p.Domain); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		if err := ipc.ValidateUsername(p.User); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		baseHTML := filepath.Join("/home", p.User, "web", p.Domain, "public_html")
		laravelPub := filepath.Join(baseHTML, "public")
		newRoot := baseHTML
		if p.Mode == "laravel" {
			newRoot = laravelPub
			_ = os.MkdirAll(laravelPub, 0o755)
		}
		fixDocRootPerms(r.osInfo.ID, baseHTML)

		updated := false
		for _, cfgPath := range []string{
			fmt.Sprintf("/etc/nginx/conf.d/%s.conf", p.Domain),
			fmt.Sprintf("/etc/nginx/sites-available/%s.conf", p.Domain),
			fmt.Sprintf("/etc/httpd/conf.d/%s.conf", p.Domain),
			fmt.Sprintf("/etc/apache2/sites-available/%s.conf", p.Domain),
		} {
			raw, err := os.ReadFile(cfgPath)
			if err != nil {
				continue
			}
			txt := string(raw)
			txt = strings.ReplaceAll(txt, laravelPub, baseHTML)
			if p.Mode == "laravel" {
				txt = strings.ReplaceAll(txt, baseHTML, laravelPub)
			}
			if err := os.WriteFile(cfgPath, []byte(txt), 0o644); err == nil {
				updated = true
			}
		}
		if !updated {
			return ipc.Response{ID: req.ID, OK: false, Error: "file konfigurasi vhost tidak ditemukan"}
		}
		var drv webdrv.WebEngineDriver = r.nginx
		if p.Engine == "apache" {
			drv = r.apache
		}
		if err := drv.TestConfig(); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: fmt.Sprintf("vhost config test failed: %v", err)}
		}
		_ = drv.Reload()
		resBytes, _ := json.Marshal(map[string]any{"doc_root": newRoot})
		return ipc.Response{ID: req.ID, OK: true, Result: resBytes}

	case "panel.enable_ssl":
		var p struct {
			Domain    string `json:"domain"`
			Webroot   string `json:"webroot"`
			Email     string `json:"email"`
			AutoRenew bool   `json:"auto_renew"`
			DataDir   string `json:"data_dir"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		if err := ipc.ValidateDomain(p.Domain); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		safeWebroot, err := filedrv.SafeJoin("/home", strings.TrimPrefix(filepath.Clean(p.Webroot), "/home"))
		if err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid webroot"}
		}
		dataDir := strings.TrimSpace(p.DataDir)
		if dataDir == "" {
			dataDir = "/opt/webpanel/data"
		}
		liveDir := filepath.Join("/etc/letsencrypt/live", p.Domain)
		certSrc := filepath.Join(liveDir, "fullchain.pem")
		keySrc := filepath.Join(liveDir, "privkey.pem")
		if _, err := os.Stat(certSrc); err != nil {
			if err := ssldrv.EnsureCertbot(r.osInfo.ID); err != nil {
				return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
			}
			paths, err := ssldrv.IssueLetsEncrypt(p.Domain, safeWebroot, p.Email)
			if err != nil {
				return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
			}
			certSrc, keySrc = paths.CertPath, paths.KeyPath
		}
		certBytes, err := os.ReadFile(certSrc)
		if err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		keyBytes, err := os.ReadFile(keySrc)
		if err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		sslDir := filepath.Join(dataDir, "ssl")
		if err := os.MkdirAll(sslDir, 0o750); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		certDst := filepath.Join(sslDir, "panel.crt")
		keyDst := filepath.Join(sslDir, "panel.key")
		if err := os.WriteFile(certDst, certBytes, 0o644); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		if err := os.WriteFile(keyDst, keyBytes, 0o600); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		if info, err := os.Stat(dataDir); err == nil {
			if st, ok := info.Sys().(*syscall.Stat_t); ok {
				uid, gid := int(st.Uid), int(st.Gid)
				_ = os.Chown(sslDir, uid, gid)
				_ = os.Chown(certDst, uid, gid)
				_ = os.Chown(keyDst, uid, gid)
			}
		}
		if p.AutoRenew {
			_ = ssldrv.EnsureAutoRenew()
			hook := fmt.Sprintf("#!/usr/bin/env bash\ncp -f %q %q && cp -f %q %q && chmod 0644 %q && chmod 0600 %q && systemctl restart panel-web\n",
				certSrc, certDst, keySrc, keyDst, certDst, keyDst)
			_ = os.MkdirAll("/etc/letsencrypt/renewal-hooks/deploy", 0o755)
			_ = os.WriteFile("/etc/letsencrypt/renewal-hooks/deploy/nusapanel-panel.sh", []byte(hook), 0o755)
		}
		if _, err := exec.LookPath("systemd-run"); err == nil {
			_ = exec.Command("systemd-run", "--on-active=2s", "--unit=nusapanel-panel-ssl-restart", "systemctl", "restart", "panel-web").Run()
		}
		b, _ := json.Marshal(map[string]any{"domain": p.Domain, "url": "https://" + p.Domain + ":8443"})
		return ipc.Response{ID: req.ID, OK: true, Result: b}

	case "panel.disable_ssl":
		var p struct {
			DataDir string `json:"data_dir"`
		}
		_ = json.Unmarshal(req.Params, &p)
		dataDir := strings.TrimSpace(p.DataDir)
		if dataDir == "" {
			dataDir = "/opt/webpanel/data"
		}
		_ = os.Remove(filepath.Join(dataDir, "ssl", "panel.crt"))
		_ = os.Remove(filepath.Join(dataDir, "ssl", "panel.key"))
		if _, err := exec.LookPath("systemd-run"); err == nil {
			_ = exec.Command("systemd-run", "--on-active=2s", "--unit=nusapanel-panel-ssl-restart", "systemctl", "restart", "panel-web").Run()
		}
		return ipc.Response{ID: req.ID, OK: true}

	case "ssl.upload_custom":
		var p struct {
			Domain   string `json:"domain"`
			CertPEM  string `json:"cert_pem"`
			KeyPEM   string `json:"key_pem"`
			CABundle string `json:"ca_bundle"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		if err := ipc.ValidateDomain(p.Domain); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		paths, err := ssldrv.SaveCustomCert(p.Domain, p.CertPEM, p.KeyPEM, p.CABundle)
		if err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		b, _ := json.Marshal(paths)
		return ipc.Response{ID: req.ID, OK: true, Result: b}

	case "vhost.delete":
		var p struct {
			Domain string `json:"domain"`
			Engine string `json:"engine"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		if err := ipc.ValidateDomain(p.Domain); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		if p.Engine == "apache" {
			_ = r.apache.DeleteVhost(p.Domain)
		} else {
			_ = r.nginx.DeleteVhost(p.Domain)
		}
		return ipc.Response{ID: req.ID, OK: true}

	case "site.app_install":
		var p struct {
			AppID   string `json:"app_id"`
			DocRoot string `json:"doc_root"`
			GitURL  string `json:"git_url"`
			Version string `json:"version"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		safeDocRoot, err := filedrv.SafeJoin("/home", strings.TrimPrefix(filepath.Clean(p.DocRoot), "/home"))
		if err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid doc_root"}
		}
		msg, err := appdrv.InstallOfficialApp(p.AppID, safeDocRoot, p.GitURL, p.Version)
		if err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		fixDocRootPerms(r.osInfo.ID, safeDocRoot)
		b, _ := json.Marshal(map[string]any{"message": msg})
		return ipc.Response{ID: req.ID, OK: true, Result: b}

	case "app.create":
		var p struct {
			Name      string `json:"name"`
			Runtime   string `json:"runtime"`
			User      string `json:"user"`
			WorkDir   string `json:"work_dir"`
			ExecStart string `json:"exec_start"`
			Port      int    `json:"port"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		if err := ipc.ValidateUsername(p.User); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		userWebBase := filepath.Join("/home", p.User, "web")
		safeWorkDir, err := filedrv.SafeJoin(userWebBase, strings.TrimPrefix(filepath.Clean(p.WorkDir), userWebBase))
		if err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid work_dir"}
		}
		err = r.appMgr.CreateOrUpdate(appdrv.AppSpec{
			Name:      p.Name,
			Runtime:   p.Runtime,
			User:      p.User,
			WorkDir:   safeWorkDir,
			ExecStart: p.ExecStart,
			Port:      p.Port,
		})
		if err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		b, _ := json.Marshal(map[string]any{"unit": appdrv.UnitName(p.Name)})
		return ipc.Response{ID: req.ID, OK: true, Result: b}

	case "app.control":
		var p struct {
			Name   string `json:"name"`
			Action string `json:"action"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		if err := r.appMgr.Control(p.Name, p.Action); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		return ipc.Response{ID: req.ID, OK: true}

	case "app.logs":
		var p struct {
			Name  string `json:"name"`
			Lines int    `json:"lines"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		logs, err := r.appMgr.Logs(p.Name, p.Lines)
		if err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		b, _ := json.Marshal(map[string]any{"logs": logs})
		return ipc.Response{ID: req.ID, OK: true, Result: b}

	case "db.create":
		var p struct {
			Engine  string `json:"engine"`
			DBName  string `json:"db_name"`
			DBUser  string `json:"db_user"`
			DBPass  string `json:"db_pass"`
			SysUser string `json:"sys_user"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		spec := dbdrv.DBSpec{
			Engine:  dbdrv.Engine(p.Engine),
			DBName:  p.DBName,
			DBUser:  p.DBUser,
			DBPass:  p.DBPass,
			SysUser: p.SysUser,
		}
		var drv dbdrv.DatabaseDriver
		switch spec.Engine {
		case dbdrv.EnginePostgreSQL:
			drv = r.pg
		case dbdrv.EngineSQLite:
			drv = r.sqliteU
		default:
			drv = r.maria
		}
		if err := drv.Create(spec); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		return ipc.Response{ID: req.ID, OK: true}

	case "db.delete":
		var p struct {
			Engine  string `json:"engine"`
			DBName  string `json:"db_name"`
			DBUser  string `json:"db_user"`
			SysUser string `json:"sys_user"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		spec := dbdrv.DBSpec{
			Engine:  dbdrv.Engine(p.Engine),
			DBName:  p.DBName,
			DBUser:  p.DBUser,
			SysUser: p.SysUser,
		}
		var drv dbdrv.DatabaseDriver
		switch spec.Engine {
		case dbdrv.EnginePostgreSQL:
			drv = r.pg
		case dbdrv.EngineSQLite:
			drv = r.sqliteU
		default:
			drv = r.maria
		}
		if err := drv.Drop(spec); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		return ipc.Response{ID: req.ID, OK: true}

	case "db.reset_password":
		var p struct {
			Engine  string `json:"engine"`
			DBName  string `json:"db_name"`
			DBUser  string `json:"db_user"`
			NewPass string `json:"new_pass"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		if p.Engine == "postgresql" {
			if err := r.pg.Create(dbdrv.DBSpec{Engine: dbdrv.EnginePostgreSQL, DBName: p.DBName, DBUser: p.DBUser, DBPass: p.NewPass}); err != nil {
				return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
			}
			return ipc.Response{ID: req.ID, OK: true}
		}
		if err := dbdrv.ResetPasswordMariaDB(p.DBName, p.DBUser, p.NewPass); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		return ipc.Response{ID: req.ID, OK: true}

	case "db.remote":
		var p struct {
			Engine      string `json:"engine"`
			DBName      string `json:"db_name"`
			DBUser      string `json:"db_user"`
			DBPass      string `json:"db_pass"`
			AllowedHost string `json:"allowed_host"`
			Enable      bool   `json:"enable"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		if p.Engine == "" || p.Engine == "mariadb" {
			if err := r.maria.SetRemoteAccess(p.DBName, p.DBUser, p.DBPass, p.AllowedHost, p.Enable); err != nil {
				return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
			}
			return ipc.Response{ID: req.ID, OK: true}
		}
		return ipc.Response{ID: req.ID, OK: false, Error: "remote toggle currently supported for mariadb"}

	case "fw.allow_port":
		var p struct {
			Backend   string `json:"backend"`
			Port      int    `json:"port"`
			PortRange string `json:"port_range"`
			Proto     string `json:"proto"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		if p.PortRange != "" && p.Backend != "csf" {
			if err := r.fwd.AllowPortRange(p.PortRange, p.Proto); err != nil {
				return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
			}
			return ipc.Response{ID: req.ID, OK: true}
		}
		var fw fwdrv.FirewallDriver = r.fwd
		if p.Backend == "csf" {
			fw = r.csf
		}
		if err := fw.AllowPort(p.Port, p.Proto); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		return ipc.Response{ID: req.ID, OK: true}

	case "fw.deny_port":
		var p struct {
			Backend   string `json:"backend"`
			PortRange string `json:"port_range"`
			Proto     string `json:"proto"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		if err := r.fwd.DenyPortRange(p.PortRange, p.Proto); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		return ipc.Response{ID: req.ID, OK: true}

	case "fw.whitelist_ip":
		var p struct {
			Backend string `json:"backend"`
			IP      string `json:"ip"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		if err := r.fwd.WhitelistIPOrCIDR(p.IP); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		return ipc.Response{ID: req.ID, OK: true}

	case "fw.block_ip":
		var p struct {
			Backend string `json:"backend"`
			IP      string `json:"ip"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		var fw fwdrv.FirewallDriver = r.fwd
		if p.Backend == "csf" {
			fw = r.csf
		}
		if err := fw.BlockIP(p.IP); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		return ipc.Response{ID: req.ID, OK: true}

	case "fw.unblock_ip":
		var p struct {
			Backend string `json:"backend"`
			IP      string `json:"ip"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		var fw fwdrv.FirewallDriver = r.fwd
		if p.Backend == "csf" {
			fw = r.csf
		}
		if err := fw.UnblockIP(p.IP); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		return ipc.Response{ID: req.ID, OK: true}

	case "fw.apply_defaults":
		var p struct {
			Backend string `json:"backend"`
			Profile string `json:"profile"` // "standard" | "powerful"
			AdminIP string `json:"admin_ip"`
		}
		_ = json.Unmarshal(req.Params, &p)
		if p.Profile == "" {
			p.Profile = "standard"
		}
		var fw fwdrv.FirewallDriver = r.fwd
		if p.Backend == "csf" {
			fw = r.csf
		}
		allowPorts := []int{22, 80, 443, 8443, 21}
		if p.Profile == "powerful" {
			allowPorts = []int{80, 443, 22, 8443}
			if p.Backend != "csf" {
				_ = r.fwd.DenyPortRange("21", "tcp")
				_ = r.fwd.DenyPortRange("53", "tcp")
				_ = r.fwd.DenyPortRange("53", "udp")
				if p.AdminIP != "" {
					_ = r.fwd.WhitelistIPOrCIDR(p.AdminIP)
				}
			}
		}
		for _, port := range allowPorts {
			if err := fw.AllowPort(port, "tcp"); err != nil {
				return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
			}
		}
		return ipc.Response{ID: req.ID, OK: true}

	case "dns.create_zone":
		var p struct {
			Domain     string `json:"domain"`
			Nameserver string `json:"nameserver"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		if err := r.pdns.CreateZone(p.Domain, p.Nameserver); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		return ipc.Response{ID: req.ID, OK: true}

	case "dns.add_record":
		var p struct {
			Domain  string `json:"domain"`
			Name    string `json:"name"`
			Type    string `json:"type"`
			TTL     int    `json:"ttl"`
			Content string `json:"content"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		if err := r.pdns.AddRecord(p.Domain, p.Name, p.Type, p.TTL, p.Content); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		return ipc.Response{ID: req.ID, OK: true}

	case "ftp.create":
		var p struct {
			FTPUser  string `json:"ftp_user"`
			SysUser  string `json:"sys_user"`
			HomeDir  string `json:"home_dir"`
			Password string `json:"password"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		if err := ipc.ValidateUsername(p.SysUser); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		userWebBase := filepath.Join("/home", p.SysUser, "web")
		safeHomeDir, err := filedrv.SafeJoin(userWebBase, strings.TrimPrefix(filepath.Clean(p.HomeDir), userWebBase))
		if err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid home_dir"}
		}
		if err := ftpdrv.CreateVirtualUser(p.FTPUser, p.SysUser, safeHomeDir, p.Password); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		return ipc.Response{ID: req.ID, OK: true}

	case "file.list":
		var p struct {
			User    string `json:"user"`
			RelPath string `json:"rel_path"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		if err := ipc.ValidateUsername(p.User); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		entries, err := filedrv.ListDir(filepath.Join("/home", p.User, "web"), p.RelPath)
		if err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		b, _ := json.Marshal(map[string]any{"entries": entries})
		return ipc.Response{ID: req.ID, OK: true, Result: b}

	case "file.read":
		var p struct {
			User    string `json:"user"`
			RelPath string `json:"rel_path"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		if err := ipc.ValidateUsername(p.User); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		content, err := filedrv.ReadFile(filepath.Join("/home", p.User, "web"), p.RelPath)
		if err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		b, _ := json.Marshal(map[string]any{"content": content})
		return ipc.Response{ID: req.ID, OK: true, Result: b}

	case "file.write":
		var p struct {
			User       string `json:"user"`
			RelPath    string `json:"rel_path"`
			Content    string `json:"content"`
			ContentB64 string `json:"content_b64"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		if err := ipc.ValidateUsername(p.User); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		if p.ContentB64 != "" {
			raw, err := base64.StdEncoding.DecodeString(p.ContentB64)
			if err != nil {
				return ipc.Response{ID: req.ID, OK: false, Error: "invalid base64 content"}
			}
			if err := filedrv.WriteBytes(filepath.Join("/home", p.User, "web"), p.RelPath, raw); err != nil {
				return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
			}
			return ipc.Response{ID: req.ID, OK: true}
		}
		if err := filedrv.WriteFile(filepath.Join("/home", p.User, "web"), p.RelPath, p.Content); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		return ipc.Response{ID: req.ID, OK: true}

	case "file.write_chunk":
		var p struct {
			User       string `json:"user"`
			RelPath    string `json:"rel_path"`
			ContentB64 string `json:"content_b64"`
			Reset      bool   `json:"reset"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		if err := ipc.ValidateUsername(p.User); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		raw, err := base64.StdEncoding.DecodeString(p.ContentB64)
		if err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid base64 chunk"}
		}
		if err := filedrv.WriteChunk(filepath.Join("/home", p.User, "web"), p.RelPath, raw, p.Reset); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		return ipc.Response{ID: req.ID, OK: true}

	case "file.mkdir":
		var p struct {
			User    string `json:"user"`
			RelPath string `json:"rel_path"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		if err := ipc.ValidateUsername(p.User); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		target, err := filedrv.SafeJoin(filepath.Join("/home", p.User, "web"), p.RelPath)
		if err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		if err := os.MkdirAll(target, 0o755); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		return ipc.Response{ID: req.ID, OK: true}

	case "file.delete":
		var p struct {
			User    string `json:"user"`
			RelPath string `json:"rel_path"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		if err := ipc.ValidateUsername(p.User); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		if err := filedrv.DeletePath(filepath.Join("/home", p.User, "web"), p.RelPath); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		return ipc.Response{ID: req.ID, OK: true}

	case "file.rename":
		var p struct {
			User   string `json:"user"`
			SrcRel string `json:"src_rel"`
			DstRel string `json:"dst_rel"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		if err := ipc.ValidateUsername(p.User); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		if err := filedrv.RenameOrMove(filepath.Join("/home", p.User, "web"), p.SrcRel, p.DstRel); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		return ipc.Response{ID: req.ID, OK: true}

	case "file.copy":
		var p struct {
			User   string `json:"user"`
			SrcRel string `json:"src_rel"`
			DstRel string `json:"dst_rel"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		if err := ipc.ValidateUsername(p.User); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		if err := filedrv.CopyPath(filepath.Join("/home", p.User, "web"), p.SrcRel, p.DstRel); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		return ipc.Response{ID: req.ID, OK: true}

	case "file.chmod":
		var p struct {
			User    string `json:"user"`
			RelPath string `json:"rel_path"`
			Mode    string `json:"mode"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		if err := ipc.ValidateUsername(p.User); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		if err := filedrv.ChmodPath(filepath.Join("/home", p.User, "web"), p.RelPath, p.Mode); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		return ipc.Response{ID: req.ID, OK: true}

	case "file.compress":
		var p struct {
			User    string `json:"user"`
			RelPath string `json:"rel_path"`
			ZipRel  string `json:"zip_rel"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		if err := ipc.ValidateUsername(p.User); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		if err := filedrv.CompressZip(filepath.Join("/home", p.User, "web"), p.RelPath, p.ZipRel); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		return ipc.Response{ID: req.ID, OK: true}

	case "file.extract":
		var p struct {
			User    string `json:"user"`
			ZipRel  string `json:"zip_rel"`
			DestRel string `json:"dest_rel"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		if err := ipc.ValidateUsername(p.User); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		webRoot := filepath.Join("/home", p.User, "web")
		count, bytesOut, err := filedrv.ExtractArchive(webRoot, p.ZipRel, p.DestRel)
		if err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		if dst, derr := filedrv.SafeJoin(webRoot, p.DestRel); derr == nil {
			fixDocRootPerms(r.osInfo.ID, dst)
		}
		resBytes, _ := json.Marshal(map[string]any{
			"files_extracted": count,
			"bytes_extracted": bytesOut,
		})
		return ipc.Response{ID: req.ID, OK: true, Result: resBytes}

	case "backup.create":
		var p struct {
			Domain   string `json:"domain"`
			User     string `json:"user"`
			Scope    string `json:"scope"`
			DBName   string `json:"db_name"`
			DBEngine string `json:"db_engine"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		if err := ipc.ValidateDomain(p.Domain); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		if err := ipc.ValidateUsername(p.User); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		archivePath, sizeBytes, err := backupdrv.CreateBackup(p.Domain, p.User, p.Scope, p.DBName, p.DBEngine)
		if err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		b, _ := json.Marshal(map[string]any{
			"archive_path": archivePath,
			"file_name":    filepath.Base(archivePath),
			"size_bytes":   sizeBytes,
		})
		return ipc.Response{ID: req.ID, OK: true, Result: b}

	case "backup.restore":
		var p struct {
			ArchivePath string `json:"archive_path"`
			Domain      string `json:"domain"`
			User        string `json:"user"`
			Engine      string `json:"engine"`
			PHPVersion  string `json:"php_version"`
			DBName      string `json:"db_name"`
			DBEngine    string `json:"db_engine"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		if err := ipc.ValidateDomain(p.Domain); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		if err := ipc.ValidateUsername(p.User); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		cleanArchive := filepath.Clean(p.ArchivePath)
		if !strings.HasPrefix(cleanArchive, backupdrv.BackupRootDir+string(filepath.Separator)) {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid archive path"}
		}
		meta, err := backupdrv.RestoreBackup(cleanArchive, p.Domain, p.User, p.DBName, p.DBEngine)
		if err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		docRoot := filepath.Join("/home", p.User, "web", p.Domain, "public_html")
		fixDocRootPerms(r.osInfo.ID, docRoot)
		if p.PHPVersion != "" {
			_ = r.phpMgr.Reload(p.PHPVersion)
		}
		if p.Engine == "apache" {
			if err := r.apache.TestConfig(); err == nil {
				_ = r.apache.Reload()
			}
		} else {
			if err := r.nginx.TestConfig(); err == nil {
				_ = r.nginx.Reload()
			}
		}
		b, _ := json.Marshal(meta)
		return ipc.Response{ID: req.ID, OK: true, Result: b}

	case "backup.delete_file":
		var p struct {
			ArchivePath string `json:"archive_path"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		cleanArchive := filepath.Clean(p.ArchivePath)
		if !strings.HasPrefix(cleanArchive, backupdrv.BackupRootDir+string(filepath.Separator)) {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid archive path"}
		}
		if err := os.Remove(cleanArchive); err != nil && !os.IsNotExist(err) {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		return ipc.Response{ID: req.ID, OK: true}

	case "site.usage":
		var p struct {
			Domain string `json:"domain"`
			User   string `json:"user"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		if err := ipc.ValidateDomain(p.Domain); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		if err := ipc.ValidateUsername(p.User); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		docRoot := filepath.Join("/home", p.User, "web", p.Domain, "public_html")
		var diskBytes int64
		_ = filepath.WalkDir(docRoot, func(_ string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			if info, ierr := d.Info(); ierr == nil {
				diskBytes += info.Size()
			}
			return nil
		})
		// Estimate transfer from access logs (nginx / httpd)
		var logBytes int64
		for _, logPath := range []string{
			fmt.Sprintf("/var/log/nginx/%s.access.log", p.Domain),
			fmt.Sprintf("/var/log/httpd/%s-access.log", p.Domain),
			fmt.Sprintf("/var/log/apache2/%s-access.log", p.Domain),
		} {
			if st, serr := os.Stat(logPath); serr == nil {
				// Approximate bandwidth served from log activity + bytes
				logBytes += st.Size() * 12
			}
		}
		resBytes, _ := json.Marshal(map[string]any{
			"storage_used_mb": float64(diskBytes) / 1024 / 1024,
			"bw_used_gb":      float64(logBytes) / 1024 / 1024 / 1024,
		})
		return ipc.Response{ID: req.ID, OK: true, Result: resBytes}

	case "site.apply_limits":
		var p struct {
			Domain     string `json:"domain"`
			User       string `json:"user"`
			PHPVersion string `json:"php_version"`
			LimitRAMMB int    `json:"limit_ram_mb"`
			LimitCPU   int    `json:"limit_cpu_pct"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: "invalid params"}
		}
		if err := ipc.ValidateDomain(p.Domain); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		if err := ipc.ValidateUsername(p.User); err != nil {
			return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
		}
		if phpdrv.IsValidVersion(p.PHPVersion) {
			maxCh := 0 // 0 => default 10 (unlimited/standard)
			if p.LimitCPU > 0 {
				maxCh = p.LimitCPU / 15
				if maxCh < 2 {
					maxCh = 2
				}
				if maxCh > 50 {
					maxCh = 50
				}
			}
			sock := r.phpMgr.SocketPath(p.Domain, p.PHPVersion)
			if err := r.phpMgr.EnsurePool(phpdrv.PoolSpec{
				Domain:        p.Domain,
				User:          p.User,
				Version:       p.PHPVersion,
				SocketPath:    sock,
				MemoryLimitMB: p.LimitRAMMB,
				MaxChildren:   maxCh,
			}); err != nil {
				return ipc.Response{ID: req.ID, OK: false, Error: err.Error()}
			}
			_ = r.phpMgr.Reload(p.PHPVersion)
		}
		return ipc.Response{ID: req.ID, OK: true}

	default:
		return ipc.Response{ID: req.ID, OK: false, Error: "unknown method: " + req.Method}
	}
}

func readMemInfo() (totalMB uint64, usedMB uint64) {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0, 0
	}
	var totalKB, availKB uint64
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		val, _ := strconv.ParseUint(fields[1], 10, 64)
		if fields[0] == "MemTotal:" {
			totalKB = val
		} else if fields[0] == "MemAvailable:" {
			availKB = val
		}
	}
	totalMB = totalKB / 1024
	if totalKB >= availKB {
		usedMB = (totalKB - availKB) / 1024
	}
	return totalMB, usedMB
}

func readDiskInfo(path string) (totalGB uint64, freeGB uint64) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return 0, 0
	}
	totalGB = (st.Blocks * uint64(st.Bsize)) / (1024 * 1024 * 1024)
	freeGB = (st.Bavail * uint64(st.Bsize)) / (1024 * 1024 * 1024)
	return totalGB, freeGB
}

func readUptime() uint64 {
	data, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return 0
	}
	fields := strings.Fields(string(data))
	if len(fields) == 0 {
		return 0
	}
	f, _ := strconv.ParseFloat(fields[0], 64)
	return uint64(f)
}

var defaultIndexTmpl = template.Must(template.New("index").Parse(`<!doctype html>
<html lang="id">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>{{.Domain}} — Didukung oleh NusaPanel</title>
  <style>
    :root { color-scheme: light; }
    * { box-sizing: border-box; margin: 0; padding: 0; }
    body {
      min-height: 100vh;
      display: flex;
      align-items: center;
      justify-content: center;
      padding: 24px;
      font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
      color: #0f172a;
      background-color: #f4f7f4;
      background-image:
        radial-gradient(circle at 15% 20%, rgba(16, 185, 129, 0.14), transparent 45%),
        radial-gradient(circle at 85% 80%, rgba(245, 158, 11, 0.12), transparent 45%),
        url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='80' height='80' viewBox='0 0 80 80'%3E%3Cg fill='none' stroke='%230f766e' stroke-opacity='0.09' stroke-width='1.2'%3E%3Cellipse cx='40' cy='20' rx='14' ry='20'/%3E%3Cellipse cx='40' cy='60' rx='14' ry='20'/%3E%3Cellipse cx='20' cy='40' rx='20' ry='14'/%3E%3Cellipse cx='60' cy='40' rx='20' ry='14'/%3E%3Ccircle cx='40' cy='40' r='5' fill='%23d97706' fill-opacity='0.08'/%3E%3Ccircle cx='0' cy='0' r='6'/%3E%3Ccircle cx='80' cy='0' r='6'/%3E%3Ccircle cx='0' cy='80' r='6'/%3E%3Ccircle cx='80' cy='80' r='6'/%3E%3C/g%3E%3C/svg%3E");
    }
    .card {
      width: 100%;
      max-width: 560px;
      background: rgba(255, 255, 255, 0.82);
      backdrop-filter: blur(18px);
      -webkit-backdrop-filter: blur(18px);
      border: 1px solid rgba(255, 255, 255, 0.9);
      border-radius: 28px;
      box-shadow: 0 24px 60px rgba(6, 95, 70, 0.12);
      padding: 36px 32px;
      text-align: center;
    }
    .logo { width: 72px; height: 72px; margin: 0 auto 18px; display: block; filter: drop-shadow(0 8px 16px rgba(16,185,129,0.2)); }
    .badge {
      display: inline-flex;
      align-items: center;
      gap: 6px;
      font-size: 12px;
      font-weight: 600;
      color: #065f46;
      background: #d1fae5;
      padding: 5px 12px;
      border-radius: 999px;
      margin-bottom: 14px;
    }
    h1 { font-size: 24px; font-weight: 700; letter-spacing: -0.02em; color: #0f172a; margin-bottom: 8px; word-break: break-word; }
    .sub { font-size: 14px; color: #475569; line-height: 1.6; margin-bottom: 22px; }
    .notice {
      text-align: left;
      background: rgba(254, 243, 199, 0.55);
      border: 1px solid rgba(245, 158, 11, 0.35);
      border-radius: 16px;
      padding: 14px 16px;
      font-size: 13px;
      color: #78350f;
      line-height: 1.55;
      margin-bottom: 20px;
    }
    .notice code {
      background: rgba(255, 255, 255, 0.85);
      padding: 2px 6px;
      border-radius: 6px;
      font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
      font-size: 12px;
      color: #92400e;
    }
    .meta {
      display: flex;
      justify-content: center;
      gap: 10px;
      flex-wrap: wrap;
      font-size: 12px;
      color: #64748b;
    }
    .meta span {
      background: rgba(241, 245, 249, 0.9);
      padding: 5px 11px;
      border-radius: 10px;
    }
    .footer { margin-top: 22px; font-size: 12px; color: #64748b; }
    .footer a { color: #059669; font-weight: 600; text-decoration: none; }
  </style>
</head>
<body>
  <main class="card">
    <svg class="logo" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64" fill="none">
      <defs>
        <linearGradient id="nusaBg" x1="0" y1="0" x2="64" y2="64" gradientUnits="userSpaceOnUse">
          <stop offset="0%" stop-color="#10b981" />
          <stop offset="55%" stop-color="#0d9488" />
          <stop offset="100%" stop-color="#065f46" />
        </linearGradient>
        <linearGradient id="wayangGold" x1="20" y1="10" x2="46" y2="54" gradientUnits="userSpaceOnUse">
          <stop offset="0%" stop-color="#fef3c7" />
          <stop offset="100%" stop-color="#fcd34d" />
        </linearGradient>
      </defs>
      <rect width="64" height="64" rx="16" fill="url(#nusaBg)" />
      <rect x="1.5" y="1.5" width="61" height="61" rx="14.5" stroke="#ffffff" stroke-opacity="0.25" stroke-width="1" />
      <path d="M32 9C21 17 15 28 15 41C15 48 22 53 32 53C42 53 49 48 49 41C49 28 43 17 32 9Z" fill="#042f2e" fill-opacity="0.25" stroke="#a7f3d0" stroke-opacity="0.35" stroke-width="1.2" />
      <path d="M23 51C23 47 24.5 44 27 42.5C24.5 41.5 23 39.5 23.5 37C21 36.5 19.5 34.5 20 31.5C18.5 30 18.5 27.5 20.5 25.5C19 22 20.5 17 25 15C27.5 13.8 29.5 12 30.5 10.5C32.5 12.5 34 15.5 33.5 18.5C36.5 17.5 39.5 18.5 41.5 20.5C43.5 22.5 44 25.5 43.2 28C45.5 29.2 47.2 31 48.5 32.2C47.5 33.5 45.8 34.2 44.2 34.3C44.5 35.6 44.2 36.8 43.2 37.6C43.8 38.6 43.4 39.8 42.2 40.3C41.8 41.8 40.2 42.8 38.2 43C39.8 44.8 41 47.5 41 51H23Z" fill="#ffffff" />
      <path d="M24.5 23.5C23 20.5 24 16.8 27.5 15.2C29.5 14.3 31 13 31.5 12C32.3 13.8 32 16 30.8 17.8C33.8 17.5 37.2 18.6 39.5 21C35 20.5 29.5 21.5 24.5 23.5Z" fill="url(#wayangGold)" />
      <path d="M35.5 27.5C37.2 26.8 39 27.1 40.5 28" stroke="#065f46" stroke-width="1.5" stroke-linecap="round" />
      <path d="M36 29.8C37.5 29.3 39 29.6 40.2 30.3" stroke="#065f46" stroke-width="1.3" stroke-linecap="round" />
      <path d="M26.5 46.5C29.5 48.2 34.5 48.2 37.5 46.5" stroke="#10b981" stroke-width="1.6" stroke-linecap="round" />
    </svg>
    <div class="badge">● Website Aktif</div>
    <h1>{{.Domain}}</h1>
    <p class="sub">Website ini sudah aktif dan didukung oleh <strong>NusaPanel</strong> — Web Control Panel ringan karya anak Indonesia.</p>
    <div class="notice">
      <strong>Langkah Berikutnya:</strong><br />
      Silakan <strong>hapus atau timpa file <code>index.html</code> ini</strong> melalui <strong>File Manager</strong> atau <strong>FTP</strong> di folder <code>public_html</code> sebelum mengupload file project Anda (WordPress, Laravel, HTML, dll.).
    </div>
    <div class="meta">
      <span>Engine: <strong>{{.Engine}}</strong></span>
      <span>Folder: <strong>public_html</strong></span>
    </div>
    <div class="footer">
      Powered by <a href="https://github.com/usman82/nusapanel" target="_blank" rel="noreferrer">NusaPanel</a> • Nusantara Open Source
    </div>
  </main>
</body>
</html>
`))

func ensureDefaultIndex(docRoot, domain, engine string) {
	for _, name := range []string{"index.html", "index.php"} {
		if _, err := os.Stat(filepath.Join(docRoot, name)); err == nil {
			return
		}
	}
	var buf bytes.Buffer
	if err := defaultIndexTmpl.Execute(&buf, struct {
		Domain string
		Engine string
	}{Domain: domain, Engine: engine}); err != nil {
		return
	}
	_ = os.WriteFile(filepath.Join(docRoot, "index.html"), buf.Bytes(), 0o644)
}

func fixDocRootPerms(osID, docRoot string) {
	webUser := "www-data"
	if osID == "almalinux" {
		if _, err := user.Lookup("apache"); err == nil {
			webUser = "apache"
		} else if _, err := user.Lookup("nginx"); err == nil {
			webUser = "nginx"
		} else {
			webUser = "nobody"
		}
	} else if _, err := user.Lookup("www-data"); err != nil {
		webUser = "nobody"
	}
	_, _ = exec.Command("chown", "-R", webUser+":"+webUser, docRoot).CombinedOutput()
	if osID == "almalinux" {
		_, _ = exec.Command("chcon", "-R", "-t", "httpd_sys_rw_content_t", docRoot).CombinedOutput()
	}
}

const nusaAdminerCSS = `/* NusaPanel Database Studio Theme */
body {
  font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif !important;
  font-size: 13px !important;
  color: #1e293b !important;
  background: linear-gradient(135deg, #f2f7f4 0%, #f8fafc 55%, #eef4f8 100%) !important;
  margin: 0 !important;
}
#h1, #version, .version, p.logout ~ p, a[href*="adminer.org"], #menu > p:first-child a img {
  display: none !important;
}
.logout {
  position: static !important;
  float: right !important;
  margin: 0 0 8px 8px !important;
}
#menu {
  position: fixed !important;
  top: 12px !important;
  left: 12px !important;
  bottom: 12px !important;
  width: 240px !important;
  margin: 0 !important;
  padding: 14px !important;
  overflow-y: auto !important;
  background: rgba(255, 255, 255, 0.88) !important;
  backdrop-filter: blur(14px) !important;
  border: 1px solid #e2e8f0 !important;
  border-radius: 16px !important;
  box-shadow: 0 8px 24px rgba(15, 23, 42, 0.05) !important;
}
#menu h1 {
  font-size: 15px !important;
  font-weight: 700 !important;
  color: #065f46 !important;
  margin: 0 0 10px 0 !important;
  padding-bottom: 8px !important;
  border-bottom: 1px solid #e2e8f0 !important;
}
#menu p, #menu ul {
  margin: 6px 0 !important;
  padding: 0 !important;
  list-style: none !important;
}
#menu a {
  display: block !important;
  padding: 5px 8px !important;
  border-radius: 8px !important;
  color: #334155 !important;
  text-decoration: none !important;
  font-size: 12px !important;
}
#menu a:hover, #menu a.active {
  background: #ecfdf5 !important;
  color: #059669 !important;
  font-weight: 600 !important;
}
#content {
  margin: 12px 14px 14px 268px !important;
  padding: 20px 22px !important;
  background: rgba(255, 255, 255, 0.9) !important;
  backdrop-filter: blur(14px) !important;
  border: 1px solid #e2e8f0 !important;
  border-radius: 16px !important;
  box-shadow: 0 8px 24px rgba(15, 23, 42, 0.05) !important;
}
#breadcrumb {
  background: #f8fafc !important;
  border: 1px solid #e2e8f0 !important;
  border-radius: 10px !important;
  padding: 7px 12px !important;
  margin: 0 0 14px 0 !important;
  font-size: 12px !important;
}
h2 {
  font-size: 16px !important;
  font-weight: 700 !important;
  color: #0f172a !important;
  margin: 0 0 12px 0 !important;
}
a { color: #059669 !important; }
input, select, textarea {
  font-family: inherit !important;
  font-size: 12px !important;
  border: 1px solid #cbd5e1 !important;
  border-radius: 9px !important;
  padding: 6px 10px !important;
  background: #ffffff !important;
  color: #0f172a !important;
}
input[type="submit"], button {
  background: #059669 !important;
  color: #ffffff !important;
  border: none !important;
  border-radius: 9px !important;
  padding: 6px 12px !important;
  font-size: 12px !important;
  font-weight: 600 !important;
  cursor: pointer !important;
}
input[type="submit"]:hover, button:hover {
  background: #10b981 !important;
}
table a, table a:visited {
  color: #059669 !important;
  text-decoration: none !important;
  font-weight: 500 !important;
}
th a, thead a, td.links a, table td:last-child a {
  display: inline-block !important;
  background: #ecfdf5 !important;
  color: #065f46 !important;
  border: 1px solid #a7f3d0 !important;
  border-radius: 8px !important;
  padding: 3px 9px !important;
  font-size: 11px !important;
  font-weight: 600 !important;
  margin: 1px 2px !important;
}
th a:hover, thead a:hover, td.links a:hover, table td:last-child a:hover {
  background: #059669 !important;
  color: #ffffff !important;
}
table {
  border-collapse: collapse !important;
  width: auto !important;
  min-width: 100% !important;
  background: #ffffff !important;
  border-radius: 12px !important;
  overflow: hidden !important;
}
th, thead td {
  background: #f1f5f9 !important;
  color: #334155 !important;
  font-weight: 600 !important;
  padding: 8px 10px !important;
  border: 1px solid #e2e8f0 !important;
}
td {
  padding: 7px 10px !important;
  border: 1px solid #f1f5f9 !important;
}
tr:hover td {
  background: #f8fafc !important;
}
.message {
  background: #ecfdf5 !important;
  color: #065f46 !important;
  border: 1px solid #a7f3d0 !important;
  border-radius: 10px !important;
  padding: 8px 12px !important;
}
.error {
  background: #fff1f2 !important;
  color: #be123c !important;
  border: 1px solid #fecdd3 !important;
  border-radius: 10px !important;
  padding: 8px 12px !important;
}
.links a {
  display: inline-block !important;
  background: #f1f5f9 !important;
  color: #334155 !important;
  padding: 4px 10px !important;
  border-radius: 8px !important;
  margin-right: 6px !important;
  text-decoration: none !important;
  font-size: 12px !important;
}
.links a:hover {
  background: #d1fae5 !important;
  color: #065f46 !important;
}
@media (max-width: 780px) {
  #menu { position: static !important; width: auto !important; margin: 10px !important; }
  #content { margin: 10px !important; }
}
`

func isValidTimezoneName(tz string) bool {
	if tz == "" || len(tz) > 64 || strings.Contains(tz, "..") || strings.HasPrefix(tz, "/") || strings.HasSuffix(tz, "/") {
		return false
	}
	parts := strings.Split(tz, "/")
	if len(parts) > 3 {
		return false
	}
	for _, p := range parts {
		if p == "" {
			return false
		}
		for i := 0; i < len(p); i++ {
			c := p[i]
			ok := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == '-' || c == '+'
			if !ok {
				return false
			}
		}
	}
	return true
}

func readSystemTimezone() (string, bool, string) {
	tz := ""
	if out, err := exec.Command("timedatectl", "show", "-p", "Timezone", "--value").Output(); err == nil {
		tz = strings.TrimSpace(string(out))
	}
	if tz == "" {
		if b, err := os.ReadFile("/etc/timezone"); err == nil {
			tz = strings.TrimSpace(string(b))
		}
	}
	if tz == "" {
		if link, err := os.Readlink("/etc/localtime"); err == nil {
			tz = strings.TrimPrefix(link, "/usr/share/zoneinfo/")
		}
	}
	if tz == "" {
		tz = "UTC"
	}
	ntpOn := false
	if out, err := exec.Command("timedatectl", "show", "-p", "NTP", "--value").Output(); err == nil {
		ntpOn = strings.TrimSpace(string(out)) == "yes"
	}
	nowStr := time.Now().Format("2006-01-02 15:04:05 MST (-07:00)")
	if out, err := exec.Command("date", "+%Y-%m-%d %H:%M:%S %Z (%z)").Output(); err == nil {
		if s := strings.TrimSpace(string(out)); s != "" {
			nowStr = s
		}
	}
	return tz, ntpOn, nowStr
}
