#!/usr/bin/env bash
set -euo pipefail

# Isolated E2E test using dedicated port 18443 and temp socket (never touches live :8443)
rm -rf /tmp/panel-e2e-data /tmp/e2e-cookies.txt /tmp/e2e-agent.sock
TEST_PASS="E2eTest_$(date +%s)_!9"

PANEL_SOCKET_PATH=/tmp/e2e-agent.sock /opt/webpanel/bin/panel-agent >/tmp/e2e-agent.log 2>&1 &
AGENT_PID=$!
sleep 1

PANEL_SOCKET_PATH=/tmp/e2e-agent.sock PANEL_LISTEN_ADDR=127.0.0.1:18443 PANEL_DATA_DIR=/tmp/panel-e2e-data /opt/webpanel/bin/panel-web >/tmp/e2e-web.log 2>&1 &
WEB_PID=$!
sleep 1

cleanup() {
  kill "$WEB_PID" "$AGENT_PID" 2>/dev/null || true
  rm -rf /tmp/panel-e2e-data /tmp/e2e-cookies.txt /tmp/e2e-agent.sock
}
trap cleanup EXIT

echo -n "UI_HTTP_CODE: "
curl -sS -o /dev/null -w "%{http_code}\n" http://127.0.0.1:18443/

echo -n "SETUP_STATUS: "
curl -sS http://127.0.0.1:18443/api/v1/setup/status
echo ""

echo -n "SETUP_INIT: "
curl -sS -X POST http://127.0.0.1:18443/api/v1/setup/init \
  -H "Content-Type: application/json" \
  -d "{\"username\":\"e2eadmin\",\"email\":\"e2e@example.local\",\"password\":\"${TEST_PASS}\"}"
echo ""

echo -n "LOGIN: "
curl -sS -c /tmp/e2e-cookies.txt -X POST http://127.0.0.1:18443/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d "{\"username\":\"e2eadmin\",\"password\":\"${TEST_PASS}\"}"
echo ""

echo -n "SYSINFO: "
curl -sS -b /tmp/e2e-cookies.txt http://127.0.0.1:18443/api/v1/system/info
echo ""

echo -n "USERS: "
curl -sS -b /tmp/e2e-cookies.txt http://127.0.0.1:18443/api/v1/users
echo ""
