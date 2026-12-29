# FAQ & Panduan Troubleshooting NusaPanel

Kumpulan solusi cepat untuk kendala di sisi infrastruktur, jaringan, DNS/Cloudflare, atau OS yang berada di luar kendali otomatis installer **NusaPanel**.

---

## 1. Cloudflare Error `521 (Web server is down)` Setelah Membuat Website

**Penyebab:**
Website baru dibuat hanya aktif di port `80` (HTTP), tetapi pengaturan **Cloudflare → SSL/TLS → Overview** memakai mode **Full** atau **Full (Strict)** sehingga Cloudflare menghubungi port `443` yang belum terbuka.

**Solusi:**
1. Ubah sementara **Cloudflare → SSL/TLS → Overview** ke **Flexible** untuk menguji HTTP port `80`, **atau**
2. Pasang SSL di menu **NusaPanel → SSL Certificates** (Let's Encrypt atau Cloudflare Origin Certificate di *Custom SSL*), lalu kembalikan mode Cloudflare ke **Full (Strict)**.

---

## 2. Gagal Terbit Free SSL (Let's Encrypt) Saat Domain Pakai Cloudflare

**Penyebab:**
Saat proxy Cloudflare (ikon awan oranye) aktif, verifikasi HTTP-01 Let's Encrypt terhenti di edge Cloudflare.

**Solusi:**
1. Di **Cloudflare → DNS**, ubah sementara status proxy domain dari **Proxied (Oranye)** menjadi **DNS Only (Abu-abu)**.
2. Klik **Issue Free SSL** di NusaPanel.
3. Setelah status SSL aktif, nyalakan kembali **Proxied (Oranye)** dan set **SSL/TLS → Full (Strict)**.

---

## 3. AlmaLinux / Rocky / CentOS / RHEL: Error `403 Forbidden`, WordPress Gagal Konek ke `WordPress.org`, atau Tidak Bisa Tulis `wp-config.php`

**Penyebab:**
Distro keluarga RHEL mengaktifkan **SELinux (`Enforcing`)** secara bawaan. Pada instalasi versi lama atau jika paket `nginx`/`httpd` dipasang belakangan, boolean/konteks SELinux bisa memblokir pembacaan folder `/home/...` atau koneksi HTTPS keluar dari PHP-FPM.

**Solusi Manual (1× di SSH Server):**
```bash
sudo setsebool -P httpd_read_user_content 1 httpd_can_network_connect 1 httpd_unified 1
sudo chown -R apache:apache /home/*/web/*/public_html
sudo chcon -R -t httpd_sys_rw_content_t /home/*/web
sudo systemctl restart php83-php-fpm nginx
```
*(Catatan: Pada NusaPanel `v1.0.15` ke atas, aturan ini sudah dijalankan otomatis oleh installer & Auto-Installer App).*

---

## 4. WordPress / Aplikasi Mengalami `413 Request Entity Too Large` Saat Upload File Besar

**Penyebab:**
Nilai PHP `upload_max_filesize` & `post_max_size` sudah besar (mis. `64M`), tetapi batas `client_max_body_size` Nginx masih `1M` bawaan sistem.

**Solusi:**
* **Lewat Panel (`v1.0.16`+):** Buka **Services & PHP → Konfigurasi PHP Utama** lalu klik **Simpan & Reload PHP** (panel otomatis menyelaraskan batas upload Nginx).
* **Manual via SSH (jika masih versi lama):**
  ```bash
  echo 'client_max_body_size 256M;' | sudo tee /etc/nginx/conf.d/99-nusapanel-upload.conf
  sudo nginx -t && sudo systemctl reload nginx
  ```

---

## 5. Panel `:8443` Tidak Bisa Dibuka dari Browser Padahal Service Aktif

**Penyebab:**
Firewall eksternal di dashboard penyedia VPS (*Cloud Security Group* / AWS / GCP / Alibaba / Vultr / Biznet) memblokir port `8443`. *(Installer NusaPanel hanya bisa membuka `firewalld` / `ufw` di dalam OS, tidak bisa mengubah firewall di luar OS).*

**Solusi:**
1. Buka **Security Group / Firewall Cloud** di dashboard provider VPS Anda, lalu izinkan **Inbound TCP Port `8443`** (serta `80` dan `443` untuk web).
2. Cek status service panel di SSH:
   ```bash
   sudo systemctl status panel-agent panel-web --no-pager
   ```

---

## 6. Nginx dan Apache Tidak Bisa Jalan Bersamaan di Port `80/443`

**Penyebab:**
Dalam satu server Linux, hanya satu proses web server yang bisa mengikat port `80` dan `443` pada waktu bersamaan.

**Solusi:**
Gunakan fitur **Switch Engine** di NusaPanel (atau hentikan salah satu di menu **Services & PHP** sebelum menyalakan engine lainnya).

---

## 7. Reset Password SuperAdmin Jika Lupa & SMTP Belum Dikonfigurasi

Jika lupa password login `admin` dan fitur *Lupa Password* belum terhubung ke SMTP Relay, buat ulang / cek melalui SSH server dengan akses `root`.

---

## 8. Rekomendasi Produksi: Mengaktifkan HTTPS untuk NusaPanel

Untuk akses panel yang aman (`https://domain-anda:8443`) tanpa mengganggu port `80/443` website:
1. Pastikan salah satu domain Anda sudah mengarah ke IP VPS.
2. Buka **NusaPanel → SSL Certificates → Free SSL untuk Akses NusaPanel (Port :8443)**.
3. Pilih domain dari daftar website Anda lalu klik **Aktifkan Free SSL Panel**.
