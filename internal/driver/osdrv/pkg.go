package osdrv

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

var allowedModules = map[string]bool{
	"nginx":      true,
	"apache2":    true,
	"httpd":      true,
	"mariadb":    true,
	"postgresql": true,
	"pdns":       true,
	"pure-ftpd":  true,
	"firewalld":  true,
	"php8.2":     true,
	"php8.3":     true,
	"php8.4":     true,
	"nodejs":     true,
	"adminer":    true,
}

func ValidateModule(mod string) error {
	if !allowedModules[mod] {
		return errors.New("unsupported module: " + mod)
	}
	return nil
}

func InstallModule(osID, mod string) (string, error) {
	if err := ValidateModule(mod); err != nil {
		return "", err
	}

	if mod == "adminer" {
		if err := os.MkdirAll("/opt/webpanel/adminer", 0o755); err != nil {
			return "", err
		}
		out, err := exec.Command("curl", "-fsSL", "https://www.adminer.org/latest.php", "-o", "/opt/webpanel/adminer/index.php").CombinedOutput()
		if err != nil {
			return string(out), fmt.Errorf("download adminer: %w", err)
		}
		return "Adminer terpasang di /opt/webpanel/adminer/index.php", nil
	}

	if osID == "ubuntu" {
		return installUbuntu(mod)
	}
	if osID == "almalinux" {
		return installAlma(mod)
	}
	return "", fmt.Errorf("unsupported OS: %s", osID)
}

func installUbuntu(mod string) (string, error) {
	var pkgs []string
	switch mod {
	case "nginx":
		pkgs = []string{"nginx"}
	case "apache2", "httpd":
		pkgs = []string{"apache2"}
	case "mariadb":
		pkgs = []string{"mariadb-server"}
	case "postgresql":
		pkgs = []string{"postgresql"}
	case "pdns":
		pkgs = []string{"pdns-server", "pdns-backend-sqlite3"}
	case "pure-ftpd":
		pkgs = []string{"pure-ftpd"}
	case "firewalld":
		pkgs = []string{"firewalld"}
	case "nodejs":
		pkgs = []string{"nodejs", "npm"}
	case "php8.2", "php8.3", "php8.4":
		// Ensure Ondrej PPA for PHP 8.2/8.3/8.4 on Ubuntu 22.04+
		_, _ = exec.Command("apt-get", "update", "-qq").CombinedOutput()
		_, _ = exec.Command("apt-get", "install", "-y", "-qq", "software-properties-common").CombinedOutput()
		_, _ = exec.Command("add-apt-repository", "-y", "ppa:ondrej/php").CombinedOutput()
		pkgs = []string{
			mod + "-fpm", mod + "-cli", mod + "-mysql", mod + "-pgsql",
			mod + "-sqlite3", mod + "-curl", mod + "-mbstring", mod + "-xml", mod + "-zip",
		}
	}

	if out, err := exec.Command("apt-get", "update", "-qq").CombinedOutput(); err != nil {
		return string(out), fmt.Errorf("apt-get update: %w", err)
	}
	args := append([]string{"install", "-y", "-qq"}, pkgs...)
	cmd := exec.Command("apt-get", args...)
	cmd.Env = append(os.Environ(), "DEBIAN_FRONTEND=noninteractive")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("apt-get install %s: %w", strings.Join(pkgs, " "), err)
	}
	return "Installed: " + strings.Join(pkgs, ", "), nil
}

func installAlma(mod string) (string, error) {
	var pkgs []string
	switch mod {
	case "nginx":
		pkgs = []string{"nginx"}
	case "apache2", "httpd":
		pkgs = []string{"httpd", "mod_ssl"}
	case "mariadb":
		pkgs = []string{"mariadb-server"}
	case "postgresql":
		pkgs = []string{"postgresql-server"}
	case "pdns":
		pkgs = []string{"pdns", "pdns-backend-sqlite"}
	case "pure-ftpd":
		pkgs = []string{"pure-ftpd"}
	case "firewalld":
		pkgs = []string{"firewalld"}
	case "nodejs":
		pkgs = []string{"nodejs", "npm"}
	case "php8.2", "php8.3", "php8.4":
		verNoDot := strings.ReplaceAll(strings.TrimPrefix(mod, "php"), ".", "")
		prefix := "php" + verNoDot + "-php-"
		pkgs = []string{prefix + "fpm", prefix + "cli", prefix + "mysqlnd", prefix + "pgsql", prefix + "mbstring", prefix + "xml"}
	}

	args := append([]string{"install", "-y", "-q"}, pkgs...)
	out, err := exec.Command("dnf", args...).CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("dnf install %s: %w", strings.Join(pkgs, " "), err)
	}
	return "Installed: " + strings.Join(pkgs, ", "), nil
}

func UpgradeSystem(osID string) (string, error) {
	if osID == "ubuntu" {
		if out, err := exec.Command("apt-get", "update", "-qq").CombinedOutput(); err != nil {
			return string(out), err
		}
		cmd := exec.Command("apt-get", "upgrade", "-y", "-qq")
		cmd.Env = append(os.Environ(), "DEBIAN_FRONTEND=noninteractive")
		out, err := cmd.CombinedOutput()
		if err != nil {
			return string(out), err
		}
		return "Sistem Ubuntu berhasil diperbarui via apt-get upgrade.", nil
	}
	if osID == "almalinux" {
		out, err := exec.Command("dnf", "upgrade", "-y", "-q").CombinedOutput()
		if err != nil {
			return string(out), err
		}
		return "Sistem AlmaLinux berhasil diperbarui via dnf upgrade.", nil
	}
	return "", fmt.Errorf("unsupported OS: %s", osID)
}
