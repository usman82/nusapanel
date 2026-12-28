# NusaPanel

**NusaPanel** adalah web hosting & server control panel open-source yang ringan, cepat, dan aman dengan arsitektur **Privilege Separation (`panel-web` + `panel-agent`)** berbasis **Go** dan **React (Apple Glass UI)**.

---

## Fitur Utama

* **Multi-Web Engine:** Mendukung **Nginx** dan **Apache** (pilih per website, lengkap dengan *Switch Engine* otomatis).
* **PHP Management (Min PHP 8.2+):** Mendukung PHP `8.2`, `8.3`, `8.4` dengan PHP-FPM Pool terisolasi + Web GUI editor `php.ini` (`memory_limit`, `upload_max_filesize`, `post_max_size`, `max_execution_time`, `max_input_vars`).
* **App Runtimes (Node.js, Go, Rust):** Menjalankan daemon aplikasi (seperti WhatsApp Gateway, API Go/Rust, SSR) via `systemd` + Reverse Proxy WebSocket.
* **Multi-DB & Adminer:** Mendukung **MariaDB**, **PostgreSQL**, dan **SQLite** dengan fitur **Buka/Tutup Remote Access** + **Adminer** (Import/Export SQL ringan).
* **File Manager & Pure-FTPd:** Upload multi-file *drag-and-drop*, edit kode, compress/extract ZIP aman (*anti Zip-Slip*), `chmod`, rename/copy/move, dan manajemen akun FTP.
* **Keamanan & Firewall:** Integrasi **FirewallD** & **CSF** dengan 2 profil preset (**Standard** vs **Powerful / Zero-Trust**), Port Range, IP Whitelist/Block CIDR, dan RBAC/ACL (`superadmin`, `reseller`, `user`).
* **Auto SSL & Custom SSL:** Sertifikat gratis **Let's Encrypt** dengan **Auto-Renewal** + upload sertifikat SSL berbayar/custom.
* **Quick App Auto-Installer:** Install langsung **WordPress**, **Laravel (`13.x`, `12.x`, `11.x`)**, **Adminer**, atau **Git Deploy** dari repositori resmi ke folder domain.
* **PowerDNS (Opsional) & SMTP Relay:** Manajemen zona DNS lokal (lewati jika pakai Cloudflare) + pengaturan notifikasi SMTP.

---

## Persyaratan Server

* **OS Didukung:**
  * **Ubuntu 22.04 LTS** atau **24.04 LTS** (`amd64` / `arm64`)
  * **AlmaLinux 9+** (`amd64` / `arm64`)
* **Hak Akses:** Root (`sudo`)
* **RAM Minimum:** 512 MB (disarankan 1 GB+)

---

## Tutorial Urutan Install di Server Baru

### Cara 1: 1-Perintah Install (Jika Release GitHub Sudah Tersedia)

Login ke VPS via SSH sebagai `root` (atau `sudo -i`), lalu jalankan:

```bash
curl -sSL https://raw.githubusercontent.com/<USERNAME_GITHUB>/nusapanel/main/scripts/install.sh | sudo bash
```

*(Ganti `<USERNAME_GITHUB>` dengan username GitHub Anda, lalu unggah binary `panel-agent` & `panel-web` ke GitHub Releases repo tersebut.)*

### Cara 2: Build & Install dari Source (Selalu Berhasil)

1. **Siapkan Git & Go (minimal Go 1.24+) + Node.js di server:**
   * **Ubuntu 22.04+:**
     ```bash
     sudo apt update && sudo apt install -y git curl tar nodejs npm
     curl -fsSL https://go.dev/dl/go1.26.0.linux-amd64.tar.gz | sudo tar -C /usr/local -xzf -
     export PATH=$PATH:/usr/local/go/bin
     ```
   * **AlmaLinux 9+:**
     ```bash
     sudo dnf install -y git curl tar nodejs npm
     curl -fsSL https://go.dev/dl/go1.26.0.linux-amd64.tar.gz | sudo tar -C /usr/local -xzf -
     export PATH=$PATH:/usr/local/go/bin
     ```

2. **Clone Repositori Resmi:**
   ```bash
   git clone https://github.com/<USERNAME_GITHUB>/nusapanel.git
   cd nusapanel
   ```

3. **Build Frontend & Binary Go (Hardened Static Build):**
   ```bash
   cd web && npm install && npm run build && cd ..
   CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /usr/local/bin/panel-agent ./cmd/panel-agent
   CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /usr/local/bin/panel-web ./cmd/panel-web
   ```

4. **Jalankan Installer Systemd & User Unprivileged:**
   ```bash
   sudo bash scripts/install.sh
   sudo systemctl daemon-reload
   sudo systemctl enable --now panel-agent panel-web
   ```

5. **Buka Panel di Browser & Jalankan Setup Wizard:**
   * Akses `http://<IP-SERVER>:8443` (disarankan pasang Nginx/Caddy TLS reverse proxy di depan port `8443` untuk produksi).
   * Buat akun **SuperAdmin** pertama Anda.
   * Klik **✨ Setup Server Otomatis** untuk memasang paket pilihan (**Nginx/Apache, PHP 8.3, MariaDB, Adminer, FirewallD, Node.js**, dll) dalam 1 klik!

---

## Cara Update NusaPanel

* **Update Service Linux (PHP, Nginx, MariaDB, Firewall):**
  Klik tombol **Update Paket Linux** di menu **Services & PHP**, atau jalankan `apt update && apt upgrade` / `dnf upgrade`.
* **Update Binary NusaPanel:**
  ```bash
  cd nusapanel && git pull
  cd web && npm install && npm run build && cd ..
  CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /usr/local/bin/panel-agent ./cmd/panel-agent
  CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /usr/local/bin/panel-web ./cmd/panel-web
  sudo systemctl restart panel-agent panel-web
  ```

---

## Lisensi

Dirilis di bawah lisensi **MIT** ([LICENSE](LICENSE)) — bebas digunakan, dimodifikasi, dan didistribusikan secara komersial maupun non-komersial.
