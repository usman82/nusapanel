package appdrv

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"text/template"
)

var appNameRegex = regexp.MustCompile(`^[a-z0-9-]{2,32}$`)

const unitTmpl = `[Unit]
Description=WebPanel App ({{.Name}} - {{.Runtime}})
After=network.target

[Service]
Type=simple
User={{.User}}
Group={{.User}}
WorkingDirectory={{.WorkDir}}
Environment=PORT={{.Port}}
EnvironmentFile=-{{.WorkDir}}/.env
ExecStart={{.ExecStart}}
Restart=always
RestartSec=3
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
`

type AppSpec struct {
	Name      string
	Runtime   string // "nodejs" | "go" | "rust"
	User      string
	WorkDir   string
	ExecStart string
	Port      int
}

type Manager struct {
	UnitDir string
}

func NewManager() *Manager {
	return &Manager{UnitDir: "/etc/systemd/system"}
}

func ValidateAppName(name string) error {
	if !appNameRegex.MatchString(name) {
		return errors.New("invalid app name (use lowercase a-z, 0-9, -)")
	}
	return nil
}

func UnitName(appName string) string {
	return "panel-app-" + appName + ".service"
}

func (m *Manager) RenderUnit(spec AppSpec) (string, error) {
	if err := ValidateAppName(spec.Name); err != nil {
		return "", err
	}
	switch spec.Runtime {
	case "nodejs", "go", "rust":
	default:
		return "", errors.New("unsupported app runtime")
	}
	if spec.Port < 1024 || spec.Port > 65535 {
		return "", errors.New("port must be between 1024 and 65535")
	}
	if strings.ContainsAny(spec.User+spec.WorkDir+spec.ExecStart+spec.Runtime, "\r\n\x00") {
		return "", errors.New("invalid control characters in app spec")
	}
	tmpl, err := template.New("unit").Parse(unitTmpl)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, spec); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func (m *Manager) CreateOrUpdate(spec AppSpec) error {
	content, err := m.RenderUnit(spec)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(m.UnitDir, 0o755); err != nil {
		return err
	}
	unitPath := filepath.Join(m.UnitDir, UnitName(spec.Name))
	if err := os.WriteFile(unitPath, []byte(content), 0o644); err != nil {
		return err
	}
	if out, err := exec.Command("systemctl", "daemon-reload").CombinedOutput(); err != nil {
		return fmt.Errorf("daemon-reload: %s: %w", string(out), err)
	}
	return nil
}

func (m *Manager) Control(name, action string) error {
	if err := ValidateAppName(name); err != nil {
		return err
	}
	switch action {
	case "start", "stop", "restart", "enable":
	default:
		return errors.New("invalid action")
	}
	out, err := exec.Command("systemctl", action, UnitName(name)).CombinedOutput()
	if err != nil {
		return fmt.Errorf("systemctl %s: %s: %w", action, string(out), err)
	}
	return nil
}

func (m *Manager) Logs(name string, lines int) (string, error) {
	if err := ValidateAppName(name); err != nil {
		return "", err
	}
	if lines <= 0 || lines > 500 {
		lines = 100
	}
	out, err := exec.Command("journalctl", "-u", UnitName(name), "-n", strconv.Itoa(lines), "--no-pager").CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("journalctl: %s: %w", string(out), err)
	}
	return string(out), nil
}
