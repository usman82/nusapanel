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

type PHPExtensionInfo struct {
	Name        string `json:"name"`
	Category    string `json:"category"`
	Description string `json:"description"`
	Installed   bool   `json:"installed"`
}

type phpExtDef struct {
	name     string
	category string
	desc     string
	ubuntu   string
	alma     string
	modMatch string
}

var phpExtCatalog = []phpExtDef{
	{name: "gd", category: "Grafik & PDF", desc: "Grafik, chart, resize gambar, QR code & render PDF (DomPDF/mPDF)", ubuntu: "gd", alma: "gd", modMatch: "gd"},
	{name: "imagick", category: "Grafik & PDF", desc: "ImageMagick untuk konversi PDF, watermark & olah gambar HD", ubuntu: "imagick", alma: "pecl-imagick", modMatch: "imagick"},
	{name: "intl", category: "Format & Cetak", desc: "Format mata uang, tanggal & bahasa (wajib Laravel/Filament)", ubuntu: "intl", alma: "intl", modMatch: "intl"},
	{name: "bcmath", category: "Keuangan & Barcode", desc: "Kalkulasi presisi tinggi untuk invoice, payment gateway & barcode", ubuntu: "bcmath", alma: "bcmath", modMatch: "bcmath"},
	{name: "opcache", category: "Performa", desc: "Cache bytecode PHP agar loading web & export PDF lebih cepat", ubuntu: "opcache", alma: "opcache", modMatch: "zend opcache"},
	{name: "exif", category: "Media", desc: "Membaca metadata & orientasi otomatis foto upload", ubuntu: "exif", alma: "exif", modMatch: "exif"},
	{name: "soap", category: "Integrasi & Cetak", desc: "Protokol SOAP API, faktur pajak/ERP & integrasi ekspedisi", ubuntu: "soap", alma: "soap", modMatch: "soap"},
	{name: "xsl", category: "Dokumen & Cetak", desc: "Transformasi XML/XSLT untuk laporan & template dokumen cetak", ubuntu: "xsl", alma: "xml", modMatch: "xsl"},
	{name: "redis", category: "Cache & Queue", desc: "Koneksi Redis untuk cache, session & queue worker Laravel", ubuntu: "redis", alma: "pecl-redis5", modMatch: "redis"},
	{name: "gmp", category: "Keamanan", desc: "Aritmatika angka besar untuk kriptografi, OAuth & WebAuthn", ubuntu: "gmp", alma: "gmp", modMatch: "gmp"},
	{name: "imap", category: "Email", desc: "Membaca kotak masuk email via IMAP dari aplikasi PHP", ubuntu: "imap", alma: "imap", modMatch: "imap"},
	{name: "ldap", category: "Autentikasi", desc: "Integrasi login Active Directory / LDAP perusahaan", ubuntu: "ldap", alma: "ldap", modMatch: "ldap"},
	{name: "calendar", category: "Utilitas", desc: "Konversi kalender & perhitungan tanggal lintas sistem", ubuntu: "calendar", alma: "common", modMatch: "calendar"},
}

func findPHPExt(ext string) (phpExtDef, bool) {
	for _, d := range phpExtCatalog {
		if d.name == ext {
			return d, true
		}
	}
	return phpExtDef{}, false
}

func ListPHPExtensions(osID, version string) ([]PHPExtensionInfo, error) {
	bin := fmt.Sprintf("/usr/bin/php%s", version)
	if osID == "almalinux" {
		verNoDot := strings.ReplaceAll(version, ".", "")
		bin = fmt.Sprintf("/opt/remi/php%s/root/usr/bin/php", verNoDot)
	}
	installedSet := map[string]bool{}
	if out, err := exec.Command(bin, "-m").CombinedOutput(); err == nil {
		for _, line := range strings.Split(string(out), "\n") {
			mod := strings.ToLower(strings.TrimSpace(line))
			if mod != "" && !strings.HasPrefix(mod, "[") {
				installedSet[mod] = true
			}
		}
	}
	res := make([]PHPExtensionInfo, 0, len(phpExtCatalog))
	for _, d := range phpExtCatalog {
		res = append(res, PHPExtensionInfo{
			Name:        d.name,
			Category:    d.category,
			Description: d.desc,
			Installed:   installedSet[d.modMatch],
		})
	}
	return res, nil
}

func InstallPHPExtension(osID, version, ext string) (string, error) {
	def, ok := findPHPExt(ext)
	if !ok {
		return "", fmt.Errorf("ekstensi PHP tidak diizinkan: %s", ext)
	}
	if osID == "ubuntu" {
		pkg := fmt.Sprintf("php%s-%s", version, def.ubuntu)
		cmd := exec.Command("apt-get", "install", "-y", "-qq", pkg)
		cmd.Env = append(os.Environ(), "DEBIAN_FRONTEND=noninteractive")
		out, err := cmd.CombinedOutput()
		if err != nil {
			return string(out), fmt.Errorf("apt-get install %s: %w", pkg, err)
		}
		return fmt.Sprintf("Ekstensi %s (%s) berhasil dipasang", ext, pkg), nil
	}
	if osID == "almalinux" {
		verNoDot := strings.ReplaceAll(version, ".", "")
		pkg := fmt.Sprintf("php%s-php-%s", verNoDot, def.alma)
		out, err := exec.Command("dnf", "install", "-y", "-q", pkg).CombinedOutput()
		if err != nil {
			return string(out), fmt.Errorf("dnf install %s: %w", pkg, err)
		}
		return fmt.Sprintf("Ekstensi %s (%s) berhasil dipasang", ext, pkg), nil
	}
	return "", fmt.Errorf("unsupported OS: %s", osID)
}

func RemovePHPExtension(osID, version, ext string) (string, error) {
	def, ok := findPHPExt(ext)
	if !ok {
		return "", fmt.Errorf("ekstensi PHP tidak diizinkan: %s", ext)
	}
	if osID == "ubuntu" {
		pkg := fmt.Sprintf("php%s-%s", version, def.ubuntu)
		cmd := exec.Command("apt-get", "remove", "-y", "-qq", pkg)
		cmd.Env = append(os.Environ(), "DEBIAN_FRONTEND=noninteractive")
		out, err := cmd.CombinedOutput()
		if err != nil {
			return string(out), fmt.Errorf("apt-get remove %s: %w", pkg, err)
		}
		return fmt.Sprintf("Ekstensi %s (%s) berhasil dihapus", ext, pkg), nil
	}
	if osID == "almalinux" {
		verNoDot := strings.ReplaceAll(version, ".", "")
		pkg := fmt.Sprintf("php%s-php-%s", verNoDot, def.alma)
		out, err := exec.Command("dnf", "remove", "-y", "-q", pkg).CombinedOutput()
		if err != nil {
			return string(out), fmt.Errorf("dnf remove %s: %w", pkg, err)
		}
		return fmt.Sprintf("Ekstensi %s (%s) berhasil dihapus", ext, pkg), nil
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
			mod + "-gd", mod + "-imagick", mod + "-intl", mod + "-bcmath",
			mod + "-opcache", mod + "-exif", mod + "-soap",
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
		pkgs = []string{
			prefix + "fpm", prefix + "cli", prefix + "mysqlnd", prefix + "pgsql",
			prefix + "pdo", prefix + "mbstring", prefix + "xml", prefix + "zip",
			prefix + "gd", prefix + "intl", prefix + "bcmath", prefix + "opcache",
			prefix + "soap", prefix + "pecl-imagick",
		}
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

type PHPExtensionInfo struct {
	Name        string `json:"name"`
	Category    string `json:"category"`
	Description string `json:"description"`
	Installed   bool   `json:"installed"`
}

type phpExtDef struct {
	name     string
	category string
	desc     string
	ubuntu   string
	alma     string
	modMatch string
}

var phpExtCatalog = []phpExtDef{
	{name: "gd", category: "Grafik & PDF", desc: "Grafik, chart, resize gambar, QR code & render PDF (DomPDF/mPDF)", ubuntu: "gd", alma: "gd", modMatch: "gd"},
	{name: "imagick", category: "Grafik & PDF", desc: "ImageMagick untuk konversi PDF, watermark & olah gambar HD", ubuntu: "imagick", alma: "pecl-imagick", modMatch: "imagick"},
	{name: "intl", category: "Format & Cetak", desc: "Format mata uang, tanggal & bahasa (wajib Laravel/Filament)", ubuntu: "intl", alma: "intl", modMatch: "intl"},
	{name: "bcmath", category: "Keuangan & Barcode", desc: "Kalkulasi presisi tinggi untuk invoice, payment gateway & barcode", ubuntu: "bcmath", alma: "bcmath", modMatch: "bcmath"},
	{name: "opcache", category: "Performa", desc: "Cache bytecode PHP agar loading web & export PDF lebih cepat", ubuntu: "opcache", alma: "opcache", modMatch: "zend opcache"},
	{name: "exif", category: "Media", desc: "Membaca metadata & orientasi otomatis foto upload", ubuntu: "exif", alma: "exif", modMatch: "exif"},
	{name: "soap", category: "Integrasi & Cetak", desc: "Protokol SOAP API, faktur pajak/ERP & integrasi ekspedisi", ubuntu: "soap", alma: "soap", modMatch: "soap"},
	{name: "xsl", category: "Dokumen & Cetak", desc: "Transformasi XML/XSLT untuk laporan & template dokumen cetak", ubuntu: "xsl", alma: "xml", modMatch: "xsl"},
	{name: "redis", category: "Cache & Queue", desc: "Koneksi Redis untuk cache, session & queue worker Laravel", ubuntu: "redis", alma: "pecl-redis5", modMatch: "redis"},
	{name: "gmp", category: "Keamanan", desc: "Aritmatika angka besar untuk kriptografi, OAuth & WebAuthn", ubuntu: "gmp", alma: "gmp", modMatch: "gmp"},
	{name: "imap", category: "Email", desc: "Membaca kotak masuk email via IMAP dari aplikasi PHP", ubuntu: "imap", alma: "imap", modMatch: "imap"},
	{name: "ldap", category: "Autentikasi", desc: "Integrasi login Active Directory / LDAP perusahaan", ubuntu: "ldap", alma: "ldap", modMatch: "ldap"},
	{name: "calendar", category: "Utilitas", desc: "Konversi kalender & perhitungan tanggal lintas sistem", ubuntu: "calendar", alma: "common", modMatch: "calendar"},
}

func findPHPExt(ext string) (phpExtDef, bool) {
	for _, d := range phpExtCatalog {
		if d.name == ext {
			return d, true
		}
	}
	return phpExtDef{}, false
}

func ListPHPExtensions(osID, version string) ([]PHPExtensionInfo, error) {
	bin := fmt.Sprintf("/usr/bin/php%s", version)
	if osID == "almalinux" {
		verNoDot := strings.ReplaceAll(version, ".", "")
		bin = fmt.Sprintf("/opt/remi/php%s/root/usr/bin/php", verNoDot)
	}
	installedSet := map[string]bool{}
	if out, err := exec.Command(bin, "-m").CombinedOutput(); err == nil {
		for _, line := range strings.Split(string(out), "\n") {
			mod := strings.ToLower(strings.TrimSpace(line))
			if mod != "" && !strings.HasPrefix(mod, "[") {
				installedSet[mod] = true
			}
		}
	}
	res := make([]PHPExtensionInfo, 0, len(phpExtCatalog))
	for _, d := range phpExtCatalog {
		res = append(res, PHPExtensionInfo{
			Name:        d.name,
			Category:    d.category,
			Description: d.desc,
			Installed:   installedSet[d.modMatch],
		})
	}
	return res, nil
}

func InstallPHPExtension(osID, version, ext string) (string, error) {
	def, ok := findPHPExt(ext)
	if !ok {
		return "", fmt.Errorf("ekstensi PHP tidak diizinkan: %s", ext)
	}
	if osID == "ubuntu" {
		pkg := fmt.Sprintf("php%s-%s", version, def.ubuntu)
		cmd := exec.Command("apt-get", "install", "-y", "-qq", pkg)
		cmd.Env = append(os.Environ(), "DEBIAN_FRONTEND=noninteractive")
		out, err := cmd.CombinedOutput()
		if err != nil {
			return string(out), fmt.Errorf("apt-get install %s: %w", pkg, err)
		}
		return fmt.Sprintf("Ekstensi %s (%s) berhasil dipasang", ext, pkg), nil
	}
	if osID == "almalinux" {
		verNoDot := strings.ReplaceAll(version, ".", "")
		pkg := fmt.Sprintf("php%s-php-%s", verNoDot, def.alma)
		out, err := exec.Command("dnf", "install", "-y", "-q", pkg).CombinedOutput()
		if err != nil {
			return string(out), fmt.Errorf("dnf install %s: %w", pkg, err)
		}
		return fmt.Sprintf("Ekstensi %s (%s) berhasil dipasang", ext, pkg), nil
	}
	return "", fmt.Errorf("unsupported OS: %s", osID)
}

func RemovePHPExtension(osID, version, ext string) (string, error) {
	def, ok := findPHPExt(ext)
	if !ok {
		return "", fmt.Errorf("ekstensi PHP tidak diizinkan: %s", ext)
	}
	if osID == "ubuntu" {
		pkg := fmt.Sprintf("php%s-%s", version, def.ubuntu)
		cmd := exec.Command("apt-get", "remove", "-y", "-qq", pkg)
		cmd.Env = append(os.Environ(), "DEBIAN_FRONTEND=noninteractive")
		out, err := cmd.CombinedOutput()
		if err != nil {
			return string(out), fmt.Errorf("apt-get remove %s: %w", pkg, err)
		}
		return fmt.Sprintf("Ekstensi %s (%s) berhasil dihapus", ext, pkg), nil
	}
	if osID == "almalinux" {
		verNoDot := strings.ReplaceAll(version, ".", "")
		pkg := fmt.Sprintf("php%s-php-%s", verNoDot, def.alma)
		out, err := exec.Command("dnf", "remove", "-y", "-q", pkg).CombinedOutput()
		if err != nil {
			return string(out), fmt.Errorf("dnf remove %s: %w", pkg, err)
		}
		return fmt.Sprintf("Ekstensi %s (%s) berhasil dihapus", ext, pkg), nil
	}
	return "", fmt.Errorf("unsupported OS: %s", osID)
}
