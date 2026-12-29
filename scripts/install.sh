#!/usr/bin/env bash
set -euo pipefail

# NusaPanel 1-Command Installer (RHEL/Alma/Rocky/CentOS 9+ & Ubuntu 22.04+ / Debian 12+)
# Repo: https://github.com/usman82/nusapanel

REPO_SLUG="${NUSAPANEL_REPO:-usman82/nusapanel}"

if [[ $EUID -ne 0 ]]; then
  echo "Error: Jalankan installer sebagai root (sudo bash)."
  exit 1
fi

if [[ ! -f /etc/os-release ]]; then
  echo "Error: /etc/os-release tidak ditemukan."
  exit 1
fi

source /etc/os-release
echo "Terdeteksi OS: ${ID:-unknown} ${VERSION_ID:-unknown}"

case "${ID:-}" in
  almalinux|rocky|centos|rhel)
    if [[ ! "${VERSION_ID:-}" =~ ^(9|10) ]]; then
      echo "Error: ${ID} minimal versi 9."
      exit 1
    fi
    if command -v setsebool >/dev/null 2>&1; then
      setsebool -P httpd_read_user_content 1 httpd_can_network_connect 1 httpd_unified 1 >/dev/null 2>&1 || true
    fi
    ;;
  ubuntu)
    if [[ "${VERSION_ID:-}" < "22.04" ]]; then
      echo "Error: Ubuntu minimal versi 22.04."
      exit 1
    fi
    ;;
  debian)
    DEBIAN_MAJ="${VERSION_ID%%.*}"
    if [[ -z "$DEBIAN_MAJ" ]] || (( DEBIAN_MAJ < 12 )); then
      echo "Error: Debian minimal versi 12 (Bookworm)."
      exit 1
    fi
    ;;
  *)
    echo "Error: OS belum didukung. Gunakan AlmaLinux/Rocky/CentOS/RHEL 9+, Ubuntu 22.04+, atau Debian 12+."
    exit 1
    ;;
esac

if ! id -u paneluser >/dev/null 2>&1; then
  useradd --system --no-create-home --shell /usr/sbin/nologin paneluser
fi

mkdir -p /opt/webpanel/data /run/panel
chown -R paneluser:paneluser /opt/webpanel/data
chmod 0750 /opt/webpanel/data
chown root:paneluser /run/panel
chmod 0750 /run/panel

# Download release binaries if NUSAPANEL_REPO is set and binaries are not yet present
if [[ -n "$REPO_SLUG" ]] && [[ ! -x /usr/local/bin/panel-web ]]; then
  ARCH=$(uname -m)
  [[ "$ARCH" == "x86_64" ]] && ARCH="amd64"
  [[ "$ARCH" == "aarch64" ]] && ARCH="arm64"
  echo "Mengunduh binary NusaPanel ($ARCH) dari GitHub Releases..."
  curl -fsSL "https://github.com/${REPO_SLUG}/releases/latest/download/panel-agent-linux-${ARCH}" -o /usr/local/bin/panel-agent
  curl -fsSL "https://github.com/${REPO_SLUG}/releases/latest/download/panel-web-linux-${ARCH}" -o /usr/local/bin/panel-web
  chmod 0755 /usr/local/bin/panel-agent /usr/local/bin/panel-web
fi

cat >/etc/systemd/system/panel-agent.service <<'EOF'
[Unit]
Description=NusaPanel Privileged Agent
After=network.target

[Service]
Type=simple
User=root
Environment=PANEL_SOCKET_PATH=/run/panel/agent.sock
ExecStart=/usr/local/bin/panel-agent
ExecStartPost=/bin/sh -c 'for i in 1 2 3 4 5 6 7 8 9 10; do [ -S /run/panel/agent.sock ] && chown root:paneluser /run/panel/agent.sock && chmod 660 /run/panel/agent.sock && break; sleep 0.5; done'
Restart=always
RestartSec=3

[Install]
WantedBy=multi-user.target
EOF

cat >/etc/systemd/system/panel-web.service <<'EOF'
[Unit]
Description=NusaPanel Control Panel
After=network.target panel-agent.service
Requires=panel-agent.service

[Service]
Type=simple
User=paneluser
Group=paneluser
Environment=PANEL_LISTEN_ADDR=:8443
Environment=PANEL_SOCKET_PATH=/run/panel/agent.sock
Environment=PANEL_DATA_DIR=/opt/webpanel/data
ExecStart=/usr/local/bin/panel-web
Restart=always
RestartSec=3

[Install]
WantedBy=multi-user.target
EOF

if [[ -x /usr/local/bin/panel-agent ]] && [[ -x /usr/local/bin/panel-web ]]; then
  INIT_OUT=$(su -s /bin/bash paneluser -c "PANEL_DATA_DIR=/opt/webpanel/data /usr/local/bin/panel-web init-admin" 2>/dev/null || true)
  systemctl daemon-reload
  systemctl enable --now panel-agent panel-web
  if command -v firewall-cmd >/dev/null 2>&1 && systemctl is-active --quiet firewalld; then
    firewall-cmd --permanent --add-port=8443/tcp >/dev/null 2>&1 || true
    firewall-cmd --reload >/dev/null 2>&1 || true
  fi
  if command -v ufw >/dev/null 2>&1 && ufw status 2>/dev/null | grep -q "Status: active"; then
    ufw allow 8443/tcp >/dev/null 2>&1 || true
  fi
  SERVER_IP=$(hostname -I 2>/dev/null | awk '{print $1}' || true)
  [[ -z "$SERVER_IP" ]] && SERVER_IP="<IP-SERVER>"
  echo ""
  echo "=========================================================="
  echo "  NusaPanel berhasil terpasang dan aktif!"
  echo "  URL Akses : http://${SERVER_IP}:8443"
  if [[ "$INIT_OUT" == CREATED\ * ]]; then
    GEN_USER=$(echo "$INIT_OUT" | awk '{print $2}')
    GEN_PASS=$(echo "$INIT_OUT" | awk '{print $3}')
    echo "  Username  : ${GEN_USER}"
    echo "  Password  : ${GEN_PASS}"
    echo "  Catatan   : Password dibuat otomatis unik untuk server ini."
    echo "              Segera ganti password & pasang HTTPS/TLS."
  else
    echo "  Akun      : SuperAdmin sudah ada (gunakan login sebelumnya)."
  fi
  echo "=========================================================="
else
  echo "[1/2] User, direktori, dan unit systemd NusaPanel sudah siap."
  echo "[2/2] Build binary ke /usr/local/bin/panel-agent & /usr/local/bin/panel-web, lalu jalankan:"
  echo "      systemctl daemon-reload && systemctl enable --now panel-agent panel-web"
fi
