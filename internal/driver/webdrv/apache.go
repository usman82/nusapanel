package webdrv

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"text/template"
)

const apacheVhostTmpl = `<VirtualHost *:80>
    ServerName {{.Domain}}
{{range .Aliases}}    ServerAlias {{.}}
{{end}}    DocumentRoot {{.DocRoot}}

    <Directory {{.DocRoot}}>
        Options -Indexes +FollowSymLinks
        AllowOverride All
        Require all granted
    </Directory>

{{if eq .Runtime "php"}}
    <FilesMatch \.php$>
        SetHandler "proxy:unix:{{.PHPSocketPath}}|fcgi://localhost/"
    </FilesMatch>
{{else if or (eq .Runtime "nodejs") (eq .Runtime "proxy")}}
    ProxyPreserveHost On
    RewriteEngine On
    RewriteCond %{HTTP:Upgrade} websocket [NC]
    RewriteCond %{HTTP:Connection} upgrade [NC]
    RewriteRule ^/?(.*) "ws://127.0.0.1:{{.ProxyPort}}/$1" [P,L]

    ProxyPass / http://127.0.0.1:{{.ProxyPort}}/
    ProxyPassReverse / http://127.0.0.1:{{.ProxyPort}}/
{{end}}
</VirtualHost>
{{if .SSLEnabled}}
<VirtualHost *:443>
    ServerName {{.Domain}}
{{range .Aliases}}    ServerAlias {{.}}
{{end}}    DocumentRoot {{.DocRoot}}

    SSLEngine on
    SSLCertificateFile {{.SSLCertPath}}
    SSLCertificateKeyFile {{.SSLKeyPath}}

    <Directory {{.DocRoot}}>
        Options -Indexes +FollowSymLinks
        AllowOverride All
        Require all granted
    </Directory>

{{if eq .Runtime "php"}}
    <FilesMatch \.php$>
        SetHandler "proxy:unix:{{.PHPSocketPath}}|fcgi://localhost/"
    </FilesMatch>
{{else if or (eq .Runtime "nodejs") (eq .Runtime "proxy")}}
    ProxyPreserveHost On
    RewriteEngine On
    RewriteCond %{HTTP:Upgrade} websocket [NC]
    RewriteCond %{HTTP:Connection} upgrade [NC]
    RewriteRule ^/?(.*) "ws://127.0.0.1:{{.ProxyPort}}/$1" [P,L]

    ProxyPass / http://127.0.0.1:{{.ProxyPort}}/
    ProxyPassReverse / http://127.0.0.1:{{.ProxyPort}}/
{{end}}
</VirtualHost>
{{end}}
`

type ApacheDriver struct {
	ConfDir     string
	ServiceName string // "apache2" on Ubuntu, "httpd" on AlmaLinux
	IsDebian    bool
}

func NewApacheDriver(confDir, serviceName string, isDebian bool) *ApacheDriver {
	return &ApacheDriver{
		ConfDir:     confDir,
		ServiceName: serviceName,
		IsDebian:    isDebian,
	}
}

func (a *ApacheDriver) Name() Engine {
	return EngineApache
}

func (a *ApacheDriver) RenderVhost(spec VhostSpec) (string, error) {
	tmpl, err := template.New("apache").Parse(apacheVhostTmpl)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, spec); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func (a *ApacheDriver) CreateVhost(spec VhostSpec) error {
	content, err := a.RenderVhost(spec)
	if err != nil {
		return fmt.Errorf("render apache vhost: %w", err)
	}
	if err := os.MkdirAll(a.ConfDir, 0o755); err != nil {
		return err
	}
	confName := spec.Domain + ".conf"
	confPath := filepath.Join(a.ConfDir, confName)
	if err := os.WriteFile(confPath, []byte(content), 0o644); err != nil {
		return err
	}
	if a.IsDebian {
		_, _ = exec.Command("a2enmod", "-q", "proxy", "proxy_fcgi", "setenvif", "rewrite", "ssl").CombinedOutput()
		out, err := exec.Command("a2ensite", confName).CombinedOutput()
		if err != nil {
			return fmt.Errorf("a2ensite failed: %s: %w", string(out), err)
		}
	}
	return nil
}

func (a *ApacheDriver) DeleteVhost(domain string) error {
	confName := domain + ".conf"
	if a.IsDebian {
		_, _ = exec.Command("a2dissite", confName).CombinedOutput()
	}
	err := os.Remove(filepath.Join(a.ConfDir, confName))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

func (a *ApacheDriver) TestConfig() error {
	out, err := exec.Command("apachectl", "configtest").CombinedOutput()
	if err != nil {
		return fmt.Errorf("apachectl configtest failed: %s: %w", string(out), err)
	}
	return nil
}

func (a *ApacheDriver) Reload() error {
	out, err := exec.Command("systemctl", "reload", a.ServiceName).CombinedOutput()
	if err != nil {
		return fmt.Errorf("reload %s failed: %s: %w", a.ServiceName, string(out), err)
	}
	return nil
}
