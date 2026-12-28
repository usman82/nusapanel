package webdrv

import (
	"strings"
	"testing"
)

func TestNginxRenderPHPAndNodeProxy(t *testing.T) {
	drv := NewNginxDriver("/tmp/nginx", "")

	phpCfg, err := drv.RenderVhost(VhostSpec{
		Domain:        "app.example.com",
		DocRoot:       "/home/arjun/web/app.example.com/public_html",
		Engine:        EngineNginx,
		Runtime:       RuntimePHP,
		PHPSocketPath: "/run/php/panel-app.example.com-php8.2.sock",
	})
	if err != nil {
		t.Fatalf("render nginx php: %v", err)
	}
	if !strings.Contains(phpCfg, "fastcgi_pass unix:/run/php/panel-app.example.com-php8.2.sock;") {
		t.Fatalf("missing php-fpm socket in nginx config:\n%s", phpCfg)
	}

	nodeCfg, err := drv.RenderVhost(VhostSpec{
		Domain:    "wa.niagapulse.com",
		DocRoot:   "/home/arjun/web/wa.niagapulse.com/public_html",
		Engine:    EngineNginx,
		Runtime:   RuntimeNodeJS,
		ProxyPort: 3000,
	})
	if err != nil {
		t.Fatalf("render nginx node: %v", err)
	}
	if !strings.Contains(nodeCfg, "proxy_pass http://127.0.0.1:3000;") || !strings.Contains(nodeCfg, "Upgrade $http_upgrade") {
		t.Fatalf("missing websocket reverse proxy in nginx config:\n%s", nodeCfg)
	}
}

func TestApacheRenderPHPAndNodeProxy(t *testing.T) {
	drv := NewApacheDriver("/tmp/apache", "apache2", true)

	cfg, err := drv.RenderVhost(VhostSpec{
		Domain:    "wa.niagapulse.com",
		DocRoot:   "/home/arjun/web/wa.niagapulse.com/public_html",
		Engine:    EngineApache,
		Runtime:   RuntimeNodeJS,
		ProxyPort: 3000,
	})
	if err != nil {
		t.Fatalf("render apache node: %v", err)
	}
	if !strings.Contains(cfg, "ProxyPass / http://127.0.0.1:3000/") {
		t.Fatalf("missing ProxyPass in apache config:\n%s", cfg)
	}
}
