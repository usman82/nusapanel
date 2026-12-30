<p align="center">
  <img src="web/public/logo.svg" width="84" alt="NusaPanel Logo" />
</p>

<h1 align="center">NusaPanel</h1>

<p align="center">
  <strong>Web Hosting &amp; Server Control Panel Open-Source Karya Anak Indonesia</strong><br />
  Ringan • Multi-Engine (Nginx &amp; Apache) • Privilege Separation • Siap VPS Mulai 512 MB RAM
</p>

---

## Tentang NusaPanel — Produk Anak Indonesia

**NusaPanel** adalah proyek *open-source* karya anak bangsa Indonesia yang dibangun dari nol menggunakan **Go** dan **React (Apple Glass UI)** untuk menjadi alternatif control panel server yang **ringan, cepat, transparan, dan bebas biaya lisensi** (lisensi **MIT**).

Cocok untuk developer Laravel, WordPress, Node.js (WhatsApp Gateway / API), Go, Rust, UMKM, hingga agensi dan penyedia layanan web lokal yang menginginkan kendali penuh atas VPS mereka tanpa beban RAM besar.

---

## Kelebihan NusaPanel

1. **Super Ringan & Hemat RAM:**
   * Dikompilasi menjadi *static binary* Go + database **SQLite WAL** ter-index, berjalan mulus di VPS mulai **512 MB RAM**.
2. **Keamanan Arsitektur *Privilege Separation*:**
   * Memisahkan proses **`panel-web`** (berjalan sebagai user *unprivileged* `paneluser`) dan **`panel-agent`** (berjalan sebagai `root`) melalui Unix socket terproteksi `SO_PEERCRED`, lengkap dengan proteksi *anti-IDOR*, *anti-SQLi*, *anti-Zip-Slip*, dan *rate-limiting*.
3. **Multi-Web Engine (Nginx & Apache):**
   * Mendukung **Nginx** dan **Apache** lengkap dengan fitur *Switch Engine* serta auto-aktivasi modul Apache (`proxy_fcgi`, `rewrite`, `ssl`) dan auto-reload PHP-FPM.
4. **Manajemen PHP 8.2+ & Ekstensi Lengkap:**
   * Mendukung **PHP 8.2, 8.3, 8.4** dengan PHP-FPM Pool terisolasi, Web GUI editor `php.ini`, serta **Manajer Ekstensi PHP** 1-klik (`gd`, `imagick`, `intl`, `bcmath`, `opcache`, `exif`, `soap`, `xsl`, `redis`, `gmp`, `imap`, `ldap`, `calendar`) untuk kebutuhan grafik, cetak PDF, dokumen Excel/Word, dan cache.
5. **App Runtimes Modern (Node.js, Go, Rust) + Redis:**
   * Menjalankan aplikasi daemon (seperti WhatsApp Gateway, bot, API Go/Rust, SSR) via `systemd` + Reverse Proxy WebSocket, serta installer **Redis Cache Server**.
6. **Multi-Database & NusaPanel Database Studio (Adminer Tertanam):**
   * Mendukung **MariaDB**, **PostgreSQL**, dan **SQLite** dengan auto-generator username & strong password, tombol buka/tutup **Remote Access**, serta **Database Studio (Adminer)** yang terintegrasi langsung di dalam panel.
7. **Backup & Restore per Domain (Lokal, Google Drive OAuth2, & Jadwal Otomatis):**
   * Backup **Full (`public_html` + Database)**, **Files saja**, atau **Database saja**, dikelompokkan rapi per domain, dengan tujuan **Lokal**, **Google Drive (`drive.file` per folder domain)**, atau **Lokal + Google Drive**, jadwal otomatis (*Hourly / Daily / Weekly*), retensi, dan **1-Click Restore**.
8. **Delegasi Hak Akses User per Domain (*Domain Access Control*):**
   * Admin/pemilik website dapat memberikan akses domain tertentu ke user lain (`editor` / `viewer`) atau membuatkan website langsung atas nama user lain, tanpa membuka akses ke domain lain.
9. **File Manager Aman, Pure-FTPd & Quick App Auto-Installer:**
   * Upload file biner *byte-identical*, editor kode, `chmod`, rename/copy/move, compress/extract ZIP *anti-Zip-Slip*, dan **Auto-Install** langsung ke domain untuk **WordPress**, **Laravel (`13.x`, `12.x`, `11.x`)**, **Adminer**, serta **Git Deploy**.
10. **Auto SSL, Firewall, Auto-Ban, GeoIP & AI Security Advisor:**
    * Sertifikat gratis **Let's Encrypt** + **Auto-Renewal**, SSL untuk domain panel sendiri, **FirewallD & CSF**, **Auto-Ban 3x salah login (blokir 2 jam + Auto-Unban)**, **IP Whitelist**, **GeoIP Country Filter (DB-IP Lite)** khusus akses panel, dan **AI Security Advisor** (*on-demand* via OpenRouter Free/Berbayar atau Cloudflare Workers AI).
11. **PowerDNS (Opsional), SMTP Relay & Keamanan Login:**
    * Manajemen zona DNS lokal (bisa dilewati jika memakai Cloudflare), notifikasi **SMTP Relay**, fitur **Lupa Password** via email, **CAPTCHA** opsional (*Offline Built-in*, *Cloudflare Turnstile*, atau *Google reCAPTCHA*), serta **auto-generate password SuperAdmin unik** setiap kali instalasi di server baru.

---

## Sistem Operasi (OS) yang Didukung

Saat ini NusaPanel mendukung penuh arsitektur **`amd64` (`x86_64`)** dan **`arm64` (`aarch64`)** pada:

* **Debian-family (`apt`):** **Ubuntu 22.04 LTS, 24.04 LTS, 26.04 LTS** *(≥ 22.04)* & **Debian 12 (Bookworm) / Debian 13 (Trixie)** *(auto-setup Sury PHP Repo)*
* **RHEL-family (`dnf`):** **AlmaLinux 9 & 10**, **Rocky Linux 9 & 10**, **CentOS Stream 9 & 10**, & **RHEL 9 & 10** *(auto-setup EPEL, Remi PHP Repo & SELinux)*

*Hak akses: `root` / `sudo` | RAM minimum: 512 MB (disarankan 1 GB+).*

---

## Tutorial Instalasi di VPS Real

### Cara 1: 1-Perintah Install (Menggunakan GitHub Releases)

Login ke VPS via SSH sebagai `root` (atau `sudo -i`), lalu jalankan:

```bash
curl -sSL https://raw.githubusercontent.com/usman82/nusapanel/main/scripts/install.sh | sudo bash
```

*(Catatan: Cara 1 membutuhkan aset binary di halaman **GitHub Releases** — otomatis dibuat oleh GitHub Actions setiap kali Anda membuat tag rilis `v1.0.0`, dst.)*

### Cara 2: Build & Install Langsung dari Source (Selalu Berhasil)

1. **Siapkan Git, Node.js, dan Go (minimal Go 1.24+):**
   * **Ubuntu 22.04+ / Debian 12+:**
     ```bash
     sudo apt update && sudo apt install -y git curl tar nodejs npm
     curl -fsSL https://go.dev/dl/go1.26.0.linux-amd64.tar.gz | sudo tar -C /usr/local -xzf -
     export PATH=$PATH:/usr/local/go/bin
     ```
   * **AlmaLinux / Rocky / CentOS Stream / RHEL 9+:**
     ```bash
     sudo dnf install -y git curl tar nodejs npm
     curl -fsSL https://go.dev/dl/go1.26.0.linux-amd64.tar.gz | sudo tar -C /usr/local -xzf -
     export PATH=$PATH:/usr/local/go/bin
     ```

2. **Clone Repositori Resmi NusaPanel:**
   ```bash
   git clone https://github.com/usman82/nusapanel.git
   cd nusapanel
   ```

3. **Build Frontend & Binary Go (Hardened Static Build):**
   ```bash
   cd web && npm install && npm run build && cd ..
   CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w" -o /usr/local/bin/panel-agent ./cmd/panel-agent
   CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w" -o /usr/local/bin/panel-web ./cmd/panel-web
   ```

4. **Jalankan Installer Systemd & Generate Password SuperAdmin:**
   ```bash
   sudo bash scripts/install.sh
   ```
   Di akhir proses, terminal akan langsung menampilkan **URL Akses (`http://<IP-VPS>:8443`)**, **Username (`admin`)**, dan **Password acak unik** untuk login pertama kali.

5. **Konfigurasi Awal di Browser:**
   * Buka `http://<IP-VPS>:8443` dan login memakai kredensial yang tampil di terminal.
   * Klik **✨ Setup Server Otomatis** untuk memasang paket pilihan (**Nginx/Apache, PHP 8.3 + ekstensi grafik/PDF/cetak, MariaDB, Adminer, FirewallD, Node.js, Redis**, dll) dalam 1 klik!
   * **Rekomendasi Produksi Publik:** Segera ganti password `admin`, pasang **Nginx / Caddy Reverse Proxy HTTPS (TLS)** di depan port `8443`, dan aktifkan **CAPTCHA** di menu *Email & Notifikasi → Keamanan Login*.

---

## Cara Update NusaPanel

* **Cek Rilis Terbaru dari Web Panel:**
  Buka menu **Services & PHP** lalu klik tombol **Cek Update NusaPanel**.
* **Update Layanan Linux (PHP, Nginx, Apache, MariaDB, Firewall):**
  Klik **Update Paket Linux** di menu **Services & PHP**, atau jalankan `apt update && apt upgrade` / `dnf upgrade`.
* **Update Binary NusaPanel dari Source:**
  ```bash
  cd nusapanel && git pull
  cd web && npm install && npm run build && cd ..
  CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w" -o /usr/local/bin/panel-agent ./cmd/panel-agent
  CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w" -o /usr/local/bin/panel-web ./cmd/panel-web
  sudo systemctl restart panel-agent panel-web
  ```

---

## Fitur Baru yang Sudah Rilis (Terbaru: `v1.0.33`)

- **`v1.0.33` — Resource Quota & Limit per Website (`0 = Unlimited`) + Role Enforcement:** Pengaturan batas **Storage (MB)**, **Bandwidth (GB)**, **RAM PHP (MB)**, dan **CPU Limit (%)** per website (nilai `0` = *Unlimited / Tidak Dibatasi*), grafik pemakaian aktual di tab *Resource Limits*, proteksi upload penuh, serta pengetatan role `reseller` vs `user` (hanya `superadmin` & `reseller` yang dapat membuat website baru).
- **`v1.0.30` – `v1.0.32` — Whitelist Segmen CIDR, Cloudflare Real-IP & Unblock FirewallD:** Dukungan segmen CIDR (mis. `103.88.201.0/24`) di IP Whitelist, filter otomatis IP whitelist & aktivitas normal admin dari Analisa AI, deteksi IP asli pengunjung di belakang Cloudflare (`CF-Connecting-IP`), perbaikan parsing JSON/Object Cloudflare Workers AI, serta tombol **Unblock IP** langsung di FirewallD.
- **`v1.0.26` – `v1.0.29` — Tabel Analisa Serangan & Blokir 1-Klik:** Ringkasan pola serangan per IP & hasil Analisa AI tampil dalam bentuk tabel terstruktur (`IP`, `Negara`, `Jumlah`, `Metode`, `Risiko`, `Rekomendasi`) lengkap dengan tombol **Blokir 2 Jam / Permanen 1-klik**.
- **`v1.0.25` — GeoIP Country Filter & AI Security Advisor:** Filter akses panel berdasarkan negara (**DB-IP Country Lite** offline + `CF-IPCountry`), label negara & statistik *Top Negara Penyerang* di log keamanan, serta **AI Security Advisor** (*on-demand* via OpenRouter Free/Berbayar atau Cloudflare Workers AI).
- **`v1.0.24` — Intrusion Log, Auto-Ban & Whitelist Manager:** Catatan aktivitas login mencurigakan, **Auto-Ban 3x salah login selama 2 jam**, goroutine **Auto-Unban** otomatis tiap 1 menit, serta tombol **Lepas Blokir** & **Whitelist IP** admin.
- **`v1.0.22` – `v1.0.23` — Domain Access Control & Polishing UI Modern:** Delegasi hak akses user per domain (`website_members`), pemilihan pemilik akun saat membuat website, ubah password mandiri, *Glassmorphism* dialog modal & toast notifications, serta *Setup Wizard* otomatis tidak mencentang ulang paket yang sudah terpasang.
- **`v1.0.17` – `v1.0.21` — Backup & Restore Lengkap + Database Studio:** Backup `public_html` + DB (Lokal & Google Drive OAuth2 per domain), jadwal & retensi otomatis, 1-Click Restore aman (*anti-Tar-Slip*), pengelompokan daftar backup per domain, serta perbaikan UI **NusaPanel Database Studio** (Adminer tertanam).

---

## FAQ & Troubleshooting

Mengalami kendala SELinux AlmaLinux, Cloudflare Error 521, Let's Encrypt, atau Cloud Firewall? Lihat panduan lengkapnya di **[docs/FAQ.md](docs/FAQ.md)**.

---

## Lisensi

Dirilis di bawah lisensi **MIT** ([LICENSE](LICENSE)) — bebas digunakan, dipelajari, dimodifikasi, dan didistribusikan secara komersial maupun non-komersial.

---

<p align="center">
  <strong>Creator &amp; Maintainer:</strong> <a href="https://github.com/usman82">Usman Arjuna (@usman82)</a><br />
  Dibuat dengan ❤️ oleh <a href="https://www.opinikoe.id/">Opinikoe.id</a> &amp; <a href="https://kolabeli.id/">kolabeli.id</a>
</p>
