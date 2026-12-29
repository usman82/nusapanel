package ssldrv

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type CertPaths struct {
	CertPath string `json:"cert_path"`
	KeyPath  string `json:"key_path"`
}

// EnsureCertbot installs certbot automatically if not present on Ubuntu or AlmaLinux.
func EnsureCertbot(osID string) error {
	if _, err := exec.LookPath("certbot"); err == nil {
		return nil
	}
	if osID == "almalinux" {
		if _, err := exec.Command("dnf", "install", "-y", "-q", "epel-release").CombinedOutput(); err != nil {
			_, _ = exec.Command("dnf", "install", "-y", "-q", "https://dl.fedoraproject.org/pub/epel/epel-release-latest-9.noarch.rpm").CombinedOutput()
		}
		out, err := exec.Command("dnf", "install", "-y", "-q", "certbot").CombinedOutput()
		if err != nil {
			return fmt.Errorf("install certbot: %s: %w", string(out), err)
		}
		return nil
	}
	if osID == "ubuntu" {
		_, _ = exec.Command("apt-get", "update", "-qq").CombinedOutput()
		cmd := exec.Command("apt-get", "install", "-y", "-qq", "certbot")
		cmd.Env = append(os.Environ(), "DEBIAN_FRONTEND=noninteractive")
		out, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("install certbot: %s: %w", string(out), err)
		}
		return nil
	}
	return errors.New("certbot not installed and unsupported OS for auto-install")
}

// IssueLetsEncrypt requests a free SSL certificate via certbot webroot without shell expansion.
func IssueLetsEncrypt(domain, webroot, email string) (*CertPaths, error) {
	if _, err := exec.LookPath("certbot"); err != nil {
		return nil, fmt.Errorf("certbot not installed (install certbot first): %w", err)
	}
	args := []string{
		"certonly",
		"--webroot",
		"-w", webroot,
		"-d", domain,
		"--non-interactive",
		"--agree-tos",
		"-m", email,
	}
	out, err := exec.Command("certbot", args...).CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("certbot failed: %s: %w", string(out), err)
	}
	base := filepath.Join("/etc/letsencrypt/live", domain)
	return &CertPaths{
		CertPath: filepath.Join(base, "fullchain.pem"),
		KeyPath:  filepath.Join(base, "privkey.pem"),
	}, nil
}

// SaveCustomCert stores a paid/custom SSL certificate, private key, and optional CA bundle.
func SaveCustomCert(domain, certPEM, keyPEM, caBundlePEM string) (*CertPaths, error) {
	if !strings.Contains(certPEM, "BEGIN CERTIFICATE") {
		return nil, errors.New("invalid certificate PEM format")
	}
	if !strings.Contains(keyPEM, "PRIVATE KEY") {
		return nil, errors.New("invalid private key PEM format")
	}
	dir := filepath.Join("/etc/ssl/webpanel", domain)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	fullchain := strings.TrimSpace(certPEM) + "\n"
	if strings.TrimSpace(caBundlePEM) != "" {
		fullchain += strings.TrimSpace(caBundlePEM) + "\n"
	}
	certPath := filepath.Join(dir, "fullchain.pem")
	keyPath := filepath.Join(dir, "privkey.pem")
	if err := os.WriteFile(certPath, []byte(fullchain), 0o644); err != nil {
		return nil, err
	}
	if err := os.WriteFile(keyPath, []byte(strings.TrimSpace(keyPEM)+"\n"), 0o600); err != nil {
		return nil, err
	}
	return &CertPaths{CertPath: certPath, KeyPath: keyPath}, nil
}

// EnsureAutoRenew installs a daily cron job for Let's Encrypt auto-renewal.
func EnsureAutoRenew() error {
	cronContent := "0 3 * * * root certbot renew --quiet --deploy-hook \"systemctl reload nginx apache2 httpd 2>/dev/null || true\"\n"
	if err := os.MkdirAll("/etc/cron.d", 0o755); err != nil {
		return err
	}
	return os.WriteFile("/etc/cron.d/webpanel-ssl-renew", []byte(cronContent), 0o644)
}
