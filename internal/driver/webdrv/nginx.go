package webdrv

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"text/template"
)

const nginxVhostTmpl = `server {
    listen 80;
    server_name {{.Domain}}{{range .Aliases}} {{.}}{{end}};
    root {{.DocRoot}};
    index index.php index.html index.htm;
    client_max_body_size 256M;

    access_log /var/log/nginx/{{.Domain}}.access.log;
    error_log  /var/log/nginx/{{.Domain}}.error.log;

    location /.well-known/acme-challenge/ {
        allow all;
    }

{{if .SSLEnabled}}
    return 301 https://$host$request_uri;
}

server {
    listen 443 ssl http2;
    server_name {{.Domain}}{{range .Aliases}} {{.}}{{end}};
    root {{.DocRoot}};
    index index.php index.html index.htm;
    client_max_body_size 256M;

    ssl_certificate     {{.SSLCertPath}};
    ssl_certificate_key {{.SSLKeyPath}};
    ssl_protocols       TLSv1.2 TLSv1.3;

    access_log /var/log/nginx/{{.Domain}}.access.log;
    error_log  /var/log/nginx/{{.Domain}}.error.log;
{{end}}

{{if eq .Runtime "php"}}
    location / {
        try_files $uri $uri/ /index.php?$query_string;
    }

    location ~ \.php$ {
        include fastcgi_params;
        fastcgi_param SCRIPT_FILENAME $document_root$fastcgi_script_name;
        fastcgi_pass unix:{{.PHPSocketPath}};
    }
{{else if or (eq .Runtime "nodejs") (eq .Runtime "proxy")}}
    location / {
        proxy_pass http://127.0.0.1:{{.ProxyPort}};
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
{{else}}
    location / {
        try_files $uri $uri/ /index.html;
    }
{{end}}
}
`

type NginxDriver struct {
	ConfDir    string
	EnabledDir string // non-empty on Debian/Ubuntu
}

func NewNginxDriver(confDir, enabledDir string) *NginxDriver {
	return &NginxDriver{ConfDir: confDir, EnabledDir: enabledDir}
}

func (n *NginxDriver) Name() Engine {
	return EngineNginx
}

func (n *NginxDriver) RenderVhost(spec VhostSpec) (string, error) {
	tmpl, err := template.New("nginx").Parse(nginxVhostTmpl)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, spec); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func (n *NginxDriver) CreateVhost(spec VhostSpec) error {
	content, err := n.RenderVhost(spec)
	if err != nil {
		return fmt.Errorf("render nginx vhost: %w", err)
	}
	if err := os.MkdirAll(n.ConfDir, 0o755); err != nil {
		return err
	}
	confPath := filepath.Join(n.ConfDir, spec.Domain+".conf")
	if err := os.WriteFile(confPath, []byte(content), 0o644); err != nil {
		return err
	}
	if n.EnabledDir != "" {
		_ = os.MkdirAll(n.EnabledDir, 0o755)
		linkPath := filepath.Join(n.EnabledDir, spec.Domain+".conf")
		_ = os.Remove(linkPath)
		if err := os.Symlink(confPath, linkPath); err != nil {
			return err
		}
	}
	return nil
}

func (n *NginxDriver) DeleteVhost(domain string) error {
	if n.EnabledDir != "" {
		_ = os.Remove(filepath.Join(n.EnabledDir, domain+".conf"))
	}
	err := os.Remove(filepath.Join(n.ConfDir, domain+".conf"))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

func (n *NginxDriver) TestConfig() error {
	out, err := exec.Command("nginx", "-t").CombinedOutput()
	if err != nil {
		return fmt.Errorf("nginx -t failed: %s: %w", string(out), err)
	}
	return nil
}

func (n *NginxDriver) Reload() error {
	out, err := exec.Command("systemctl", "reload", "nginx").CombinedOutput()
	if err != nil {
		return fmt.Errorf("reload nginx failed: %s: %w", string(out), err)
	}
	return nil
}
