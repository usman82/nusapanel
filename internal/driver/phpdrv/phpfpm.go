package phpdrv

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"text/template"
)

var (
	sizeRegex       = regexp.MustCompile(`^\d+[MGK]$`)
	allowedVersions = map[string]bool{"8.2": true, "8.3": true, "8.4": true}
)

func IsValidVersion(ver string) bool {
	return allowedVersions[ver]
}

type PHPConfig struct {
	Version           string `json:"version"`
	MemoryLimit       string `json:"memory_limit"`
	UploadMaxFilesize string `json:"upload_max_filesize"`
	PostMaxSize       string `json:"post_max_size"`
	MaxExecutionTime  int    `json:"max_execution_time"`
	MaxInputVars      int    `json:"max_input_vars"`
}

func DefaultPHPConfig(version string) PHPConfig {
	return PHPConfig{
		Version:           version,
		MemoryLimit:       "256M",
		UploadMaxFilesize: "64M",
		PostMaxSize:       "64M",
		MaxExecutionTime:  60,
		MaxInputVars:      3000,
	}
}

func (m *Manager) ConfDropInPath(version string) string {
	if m.OSID == "almalinux" {
		verNoDot := strings.ReplaceAll(version, ".", "")
		return fmt.Sprintf("/etc/opt/remi/php%s/php.d/99-webpanel.ini", verNoDot)
	}
	return fmt.Sprintf("/etc/php/%s/fpm/conf.d/99-webpanel.ini", version)
}

func (m *Manager) GetConfig(version string) PHPConfig {
	cfg := DefaultPHPConfig(version)
	data, err := os.ReadFile(m.ConfDropInPath(version))
	if err != nil {
		return cfg
	}
	for _, line := range strings.Split(string(data), "\n") {
		parts := strings.SplitN(strings.TrimSpace(line), "=", 2)
		if len(parts) != 2 {
			continue
		}
		k := strings.TrimSpace(parts[0])
		v := strings.TrimSpace(parts[1])
		switch k {
		case "memory_limit":
			cfg.MemoryLimit = v
		case "upload_max_filesize":
			cfg.UploadMaxFilesize = v
		case "post_max_size":
			cfg.PostMaxSize = v
		case "max_execution_time":
			if n, err := strconv.Atoi(v); err == nil {
				cfg.MaxExecutionTime = n
			}
		case "max_input_vars":
			if n, err := strconv.Atoi(v); err == nil {
				cfg.MaxInputVars = n
			}
		}
	}
	return cfg
}

func (m *Manager) SaveConfig(cfg PHPConfig) error {
	if !IsValidVersion(cfg.Version) {
		return fmt.Errorf("unsupported PHP version (allowed: 8.2, 8.3, 8.4)")
	}
	if !sizeRegex.MatchString(cfg.MemoryLimit) || !sizeRegex.MatchString(cfg.UploadMaxFilesize) || !sizeRegex.MatchString(cfg.PostMaxSize) {
		return fmt.Errorf("invalid memory/size value (use e.g. 256M)")
	}
	if cfg.MaxExecutionTime < 1 || cfg.MaxExecutionTime > 3600 || cfg.MaxInputVars < 100 || cfg.MaxInputVars > 50000 {
		return fmt.Errorf("execution time or max_input_vars out of bounds")
	}
	p := m.ConfDropInPath(cfg.Version)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	content := fmt.Sprintf(
		"; Managed by WebPanel\nmemory_limit = %s\nupload_max_filesize = %s\npost_max_size = %s\nmax_execution_time = %d\nmax_input_vars = %d\n",
		cfg.MemoryLimit, cfg.UploadMaxFilesize, cfg.PostMaxSize, cfg.MaxExecutionTime, cfg.MaxInputVars,
	)
	return os.WriteFile(p, []byte(content), 0o644)
}

const fpmPoolTmpl = `[{{.Domain}}]
user = {{.User}}
group = {{.User}}

listen = {{.SocketPath}}
listen.owner = {{.ListenOwner}}
listen.group = {{.ListenOwner}}
listen.mode = 0666

pm = dynamic
pm.max_children = {{if gt .MaxChildren 0}}{{.MaxChildren}}{{else}}10{{end}}
pm.start_servers = {{if and (gt .MaxChildren 0) (lt .MaxChildren 2)}}{{.MaxChildren}}{{else}}2{{end}}
pm.min_spare_servers = 1
pm.max_spare_servers = {{if and (gt .MaxChildren 0) (lt .MaxChildren 3)}}{{.MaxChildren}}{{else}}3{{end}}
pm.max_requests = 500{{if gt .MemoryLimitMB 0}}
php_admin_value[memory_limit] = {{.MemoryLimitMB}}M{{end}}
`

type PoolSpec struct {
	Domain        string
	User          string
	ListenOwner   string
	Version       string // e.g. "8.2", "8.3", "8.4"
	SocketPath    string
	MemoryLimitMB int
	MaxChildren   int
}

type Manager struct {
	OSID string // "ubuntu" | "almalinux"
}

func NewManager(osID string) *Manager {
	return &Manager{OSID: osID}
}

func (m *Manager) PoolDir(version string) string {
	if m.OSID == "almalinux" {
		verNoDot := strings.ReplaceAll(version, ".", "")
		return fmt.Sprintf("/etc/opt/remi/php%s/php-fpm.d", verNoDot)
	}
	return fmt.Sprintf("/etc/php/%s/fpm/pool.d", version)
}

func (m *Manager) SocketPath(domain, version string) string {
	return fmt.Sprintf("/run/php/panel-%s-php%s.sock", domain, version)
}

func (m *Manager) RenderPool(spec PoolSpec) (string, error) {
	tmpl, err := template.New("fpm").Parse(fpmPoolTmpl)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, spec); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func (m *Manager) EnsurePool(spec PoolSpec) error {
	if !IsValidVersion(spec.Version) {
		return fmt.Errorf("unsupported PHP version (allowed: 8.2, 8.3, 8.4), got %s", spec.Version)
	}
	defaultWebUser := "www-data"
	if m.OSID == "almalinux" {
		if _, err := user.Lookup("apache"); err == nil {
			defaultWebUser = "apache"
		} else if _, err := user.Lookup("nginx"); err == nil {
			defaultWebUser = "nginx"
		} else {
			defaultWebUser = "nobody"
		}
	} else if _, err := user.Lookup("www-data"); err != nil {
		defaultWebUser = "nobody"
	}
	if spec.ListenOwner == "" {
		spec.ListenOwner = defaultWebUser
	}
	if spec.User == "" || spec.User == "root" {
		spec.User = defaultWebUser
	}
	if _, err := user.Lookup(spec.User); err != nil {
		spec.User = defaultWebUser
	}
	_ = os.MkdirAll("/run/php", 0o755)
	if spec.SocketPath == "" {
		spec.SocketPath = m.SocketPath(spec.Domain, spec.Version)
	}
	content, err := m.RenderPool(spec)
	if err != nil {
		return err
	}
	dir := m.PoolDir(spec.Version)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	confPath := filepath.Join(dir, spec.Domain+".conf")
	return os.WriteFile(confPath, []byte(content), 0o644)
}

func (m *Manager) Reload(version string) error {
	svc := fmt.Sprintf("php%s-fpm", version)
	if m.OSID == "almalinux" {
		verNoDot := strings.ReplaceAll(version, ".", "")
		svc = fmt.Sprintf("php%s-php-fpm", verNoDot)
	}
	out, err := exec.Command("systemctl", "reload", svc).CombinedOutput()
	if err != nil {
		return fmt.Errorf("reload %s: %s: %w", svc, string(out), err)
	}
	return nil
}

func (m *Manager) InstalledVersions() []string {
	candidates := []string{"8.2", "8.3", "8.4"}
	var installed []string
	for _, ver := range candidates {
		bin := fmt.Sprintf("/usr/bin/php%s", ver)
		if m.OSID == "almalinux" {
			verNoDot := strings.ReplaceAll(ver, ".", "")
			bin = fmt.Sprintf("/opt/remi/php%s/root/usr/bin/php", verNoDot)
		}
		if _, err := os.Stat(bin); err == nil {
			installed = append(installed, ver)
		}
	}
	return installed
}
