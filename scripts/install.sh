#!/usr/bin/env bash
set -euo pipefail

# NusaPanel 1-Command Installer (AlmaLinux 9+ & Ubuntu 22.04+)
# Repo: https://github.com/<USERNAME_GITHUB>/nusapanel

REPO_SLUG="${NUSAPANEL_REPO:-}"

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
  almalinux)
    if [[ ! "${VERSION_ID:-}" =~ ^(9|10) ]]; then
      echo "Error: AlmaLinux minimal versi 9."
      exit 1
    fi
    ;;
  ubuntu)
    if [[ "${VERSION_ID:-}" < "22.04" ]]; then
      echo "Error: Ubuntu minimal versi 22.04."
      exit 1
    fi
    ;;
  *)
    echo "Error: OS belum didukung. Gunakan AlmaLinux 9+ atau Ubuntu 22.04+."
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
Restart=always
RestartSec=3

[Install]
WantedBy=multi-user.target
EOF

cat >/etc/systemd/system/panel-web.service <<'EOF'
[Unit]
Description=NusaPanel Control Plane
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
  systemctl daemon-reload
  systemctl enable --now panel-agent panel-web
  echo "✅ NusaPanel aktif! Buka http://<IP-SERVER>:8443 untuk Setup Awal SuperAdmin."
else
  echo "[1/2] User, direktori, dan unit systemd NusaPanel sudah siap."
  echo "[2/2] Build binary ke /usr/local/bin/panel-agent & /usr/local/bin/panel-web, lalu jalankan:"
  echo "      systemctl daemon-reload && systemctl enable --now panel-agent panel-web"
fi
