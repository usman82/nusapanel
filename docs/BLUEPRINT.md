# Blueprint Arsitektur Web Panel Ringan (Multi-Engine & Multi-Runtime)

Dokumen ini adalah cetak biru (*clean-room design*) hasil REA dari CyberPanel yang dirancang ulang agar jauh lebih **ringan**, **aman (Privilege Separation)**, mendukung **multi-web engine (Nginx & Apache)**, serta siap untuk **PHP 8.2+**, **Node.js** (mis. WhatsApp Gateway / NiagaPulse), dan **Go / Rust** di masa depan.

---

## 1. Lingkungan Pengembangan (Windows + WSL2)

Pengembangan **sangat bisa dan ideal** dilakukan di laptop Windows yang memiliki **WSL2**:
* **Coding & Editing:** Dilakukan langsung di workspace Windows (`d:\Documents\Web Panel`).
* **Build & Testing Linux:** Menggunakan **WSL2 (Ubuntu 22.04+)** untuk menguji `systemd`, Unix Domain Socket (`/run/panel/agent.sock`), Nginx, Apache, PHP-FPM, dan Node.js.
* **Cross-Compile Go:** Dari Windows maupun WSL, Go bisa langsung mem-build binary Linux produksi dengan satu perintah:
  ```bash
  GOOS=linux GOARCH=amd64 go build -o dist/panel-web ./cmd/panel-web
  GOOS=linux GOARCH=amd64 go build -o dist/panel-agent ./cmd/panel-agent
  ```

---

## 2. Target Sistem Operasi & Stack Utama

* **Target OS Produksi:**
  * **AlmaLinux 9+** (`dnf`, `firewalld`, SELinux-aware, Remi Repo untuk PHP 8.2+)
  * **Ubuntu 22.04+** (`apt`, `ufw` / `firewalld`, Ondřej PPA untuk PHP 8.2+)
* **Tech Stack Panel:**
  * **Backend Core & Agent:** **Go (Golang)** — menghasilkan single static binary (~15–30 MB RAM).
  * **HTTP Framework:** **Echo** atau **Chi** (REST API + WebSocket untuk live log/terminal).
  * **Database Internal Panel:** **SQLite** (embedded, *zero-dependency*, panel tetap hidup meski MariaDB mati).
  * **Frontend Web UI:** **React + Vite + Tailwind CSS** (di-build menjadi file statis lalu di-embed ke dalam binary `panel-web` via `//go:embed`).

---

## 3. Arsitektur Keamanan: Privilege Separation (PrivSep)

Untuk menghindari celah *command injection* level `root` seperti pada arsitektur panel monolitik lama, sistem dipecah menjadi **2 binary terpisah**:

```text
[ Browser / Admin / User ]
           │ HTTPS (:8443)
           ▼
┌─────────────────────────────────────────┐
│  panel-web (User: paneluser / Non-Root) │
│  - Embedded React SPA UI                │
│  - Auth, Session/JWT, RBAC / ACL        │
│  - Validasi Input & Skema Ketat         │
│  - SQLite State Store                   │
└──────────────────┬──────────────────────┘
                   │ Unix Domain Socket (/run/panel/agent.sock)
                   │ Strict JSON-RPC (No raw shell strings!)
                   ▼
┌─────────────────────────────────────────┐
│  panel-agent (User: root)               │
│  - Eksekusi command OS terparameter     │
│  - Tulis config Nginx / Apache / FPM    │
│  - Kelola systemd, FirewallD, SSL, DB   │
└─────────────────────────────────────────┘
```

**Aturan Emas `panel-agent`:**
1. Tidak pernah menerima string perintah shell mentah (dilarang keras `sh -c "..."`).
2. Semua aksi berupa **method terstruktur** (mis. `vhost.create`, `service.restart`, `ssl.issue`) dengan validasi regex/whitelist ketat pada setiap parameter (domain, username, path, port).
3. Eksekusi OS selalu memakai `exec.Command(binary, arg1, arg2, ...)` tanpa shell intermediary.

---

## 4. Kontrak Abstraksi (Driver Pattern)

### A. `OSDriver` (AlmaLinux 9+ & Ubuntu 22.04+)
Menyamakan perbedaan path dan package manager antar distro:
* `InstallPackage(pkg string)` $\rightarrow$ `dnf` vs `apt-get`
* `ServiceControl(name, action string)` $\rightarrow$ `systemctl`
* `FirewallAllow(port int, proto string)` $\rightarrow$ `firewall-cmd` / `ufw`
* `Paths()` $\rightarrow$ Lokasi config Nginx, Apache, PHP-FPM, dan user home.

### B. `WebEngineDriver` (Nginx & Apache)
Memungkinkan pemilihan engine per-website atau default server:
* `CreateVhost(spec VhostSpec)` — mendukung mode `php-fpm`, `static`, dan `reverse-proxy` (untuk Node.js, Go, Rust + WebSocket).
* `EnableSSL(domain, certPath, keyPath string)`
* `TestConfig()` $\rightarrow$ `nginx -t` / `apachectl configtest`
* `Reload()`

### C. `RuntimeDriver` (PHP 8.2+, Node.js, Future Go/Rust)
* **PHP-FPM Driver:** Membuat pool terisolasi per user/website (`/run/php/site-<id>.sock`), mengatur versi PHP (8.2, 8.3, 8.4), dan `php.ini`.
* **App Process Driver (`systemd`):** Untuk menjalankan app **Node.js** (seperti WhatsApp Gateway di NiagaPulse) dan ke depannya **Go / Rust** sebagai daemon `systemd` terisolasi (`panel-app-<name>.service`), lengkap dengan `.env` manager dan live log streaming.

---

## 5. Skema Database Inti (SQLite)

Tabel inti pada Tahap 0:
* `users`: `id`, `username`, `email`, `password_hash`, `role` (`superadmin` | `reseller` | `user`), `status`, `created_at`
* `acls`: `id`, `role`, `permission_key` (mis. `site.create`, `db.manage`, `firewall.edit`, `app.deploy`)
* `websites`: `id`, `user_id`, `domain`, `doc_root`, `web_engine` (`nginx` | `apache`), `runtime_type` (`php` | `nodejs` | `static` | `proxy`), `runtime_version`, `ssl_enabled`, `status`
* `app_processes`: `id`, `website_id`, `name`, `work_dir`, `start_cmd`, `port`, `env_encrypted`, `systemd_unit`, `status`
* `databases`: `id`, `user_id`, `db_name`, `db_user`, `engine` (`mariadb`)
* `audit_logs`: `id`, `user_id`, `action`, `target`, `ip_address`, `created_at`

---

## 6. Roadmap Pembangunan Bertahap

1. **Tahap 0 — Core & Keamanan:** Struktur repo Go, `panel-web` + `panel-agent` via Unix Socket, SQLite, Auth + ACL/RBAC, OS Driver (AlmaLinux 9+ & Ubuntu 22.04+), dan kerangka Web UI + `install.sh` 1-perintah.
2. **Tahap 1 — Web Engine, PHP 8.2+ & Auto SSL:** Driver Nginx & Apache, PHP-FPM Manager (min PHP 8.2), dan Auto SSL Let's Encrypt.
3. **Tahap 2 — Node.js App Manager, File, FTP & Database:** Node.js Runtime & `systemd` Process Manager (untuk proyek spt NiagaPulse WA Gateway), Web File Manager (non-root), Pure-FTPd, MariaDB + phpMyAdmin.
4. **Tahap 3 — Network, Firewall & DNS:** FirewallD + CSF integration, PowerDNS (lightweight DNS server).
5. **Tahap 4 — Email Stack (Modul Opsional):** Postfix + Dovecot + Rspamd + Webmail (install on-demand).
6. **Tahap 5 — Go & Rust Runtime:** Build/deploy binary Go & Rust langsung dari panel dengan reverse proxy otomatis.
