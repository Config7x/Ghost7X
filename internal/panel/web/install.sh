#!/usr/bin/env bash
# Ghost7X agent installer. Served by the panel at /install.sh and safe to read
# before running: it only writes Ghost7X files, one systemd unit and the agent
# binary.
#
#   curl -fsSL https://panel/install.sh | sudo bash -s -- --panel URL --token TOKEN
#
set -euo pipefail

PANEL=""
TOKEN=""
NAME="$(hostname -s 2>/dev/null || echo ghost7x)"
LINK="auto"
BINARY=""
PREFIX="/usr/local/bin"
CONF_DIR="/etc/ghost7x"
STATE_DIR="/var/lib/ghost7x"
LOG_DIR="/var/log/ghost7x"

usage() {
  cat <<'EOF'
Usage: install.sh --panel URL --token TOKEN [options]

  --panel URL      Panel address, e.g. https://panel.example.com
  --token TOKEN    One-time install token from the panel
  --name NAME      Server name shown in the panel (default: hostname)
  --link MODE      Agent link transport: auto|tcp|kcp|wss|quic (default auto)
  --binary PATH    Use a local agent binary instead of downloading one
  --prefix DIR     Install prefix (default /usr/local/bin)
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --panel) PANEL="${2:-}"; shift 2 ;;
    --token) TOKEN="${2:-}"; shift 2 ;;
    --name) NAME="${2:-}"; shift 2 ;;
    --link) LINK="${2:-}"; shift 2 ;;
    --binary) BINARY="${2:-}"; shift 2 ;;
    --prefix) PREFIX="${2:-}"; shift 2 ;;
    -h|--help) usage; exit 0 ;;
    *) echo "unknown option: $1" >&2; usage; exit 2 ;;
  esac
done

if [[ -z "$PANEL" || -z "$TOKEN" ]]; then
  echo "error: --panel and --token are required" >&2
  usage
  exit 2
fi
if [[ "$(id -u)" -ne 0 ]]; then
  echo "error: run as root (sudo)" >&2
  exit 1
fi

case "$(uname -m)" in
  x86_64|amd64) ARCH="amd64" ;;
  aarch64|arm64) ARCH="arm64" ;;
  armv7l|armv7) ARCH="armv7" ;;
  i386|i686) ARCH="386" ;;
  *) echo "error: unsupported architecture $(uname -m)" >&2; exit 1 ;;
esac

install -d -m 0755 "$CONF_DIR" "$STATE_DIR" "$LOG_DIR" "$PREFIX"

TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

if [[ -n "$BINARY" ]]; then
  echo "==> using local binary $BINARY"
  install -m 0755 "$BINARY" "$PREFIX/ghost7x-agent"
else
  URL="${PANEL%/}/download/ghost7x-agent-linux-${ARCH}"
  echo "==> downloading $URL"
  if ! curl -fsSL --retry 3 --connect-timeout 15 "$URL" -o "$TMP/ghost7x-agent"; then
    echo "error: could not download the agent from the panel." >&2
    echo "       Put the binary at <panel data>/bin/ghost7x-agent-linux-${ARCH}," >&2
    echo "       or pass --binary /path/to/ghost7x-agent." >&2
    exit 1
  fi
  install -m 0755 "$TMP/ghost7x-agent" "$PREFIX/ghost7x-agent"
fi

echo "==> enrolling with $PANEL"
"$PREFIX/ghost7x-agent" enroll \
  --panel "$PANEL" \
  --token "$TOKEN" \
  --name "$NAME" \
  --link "$LINK" \
  --config "$CONF_DIR/agent.json" \
  --state-dir "$STATE_DIR" \
  --log-dir "$LOG_DIR"

if command -v systemctl >/dev/null 2>&1; then
  cat > /etc/systemd/system/ghost7x-agent.service <<EOF
[Unit]
Description=Ghost7X agent
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
ExecStart=$PREFIX/ghost7x-agent run --config $CONF_DIR/agent.json
Restart=always
RestartSec=3
LimitNOFILE=1048576
Environment=G7X_LOG_DIR=$LOG_DIR
ProtectSystem=full
PrivateTmp=true

[Install]
WantedBy=multi-user.target
EOF
  systemctl daemon-reload
  systemctl enable ghost7x-agent.service >/dev/null 2>&1 || true
  systemctl restart ghost7x-agent.service
  sleep 1
  if systemctl is-active --quiet ghost7x-agent.service; then
    echo "==> agent is running"
  else
    echo "warn: the service did not stay up; check: journalctl -u ghost7x-agent -n 50" >&2
  fi
else
  echo "==> systemd not found; start the agent yourself:"
  echo "    $PREFIX/ghost7x-agent run --config $CONF_DIR/agent.json"
fi

SYSCTL=/etc/sysctl.d/99-ghost7x.conf
if [[ ! -f "$SYSCTL" ]]; then
  cat > "$SYSCTL" <<'EOF'
# Ghost7X: enough file descriptors and UDP buffers for many tunnel flows.
fs.file-max = 1048576
net.core.rmem_max = 16777216
net.core.wmem_max = 16777216
net.ipv4.ip_local_port_range = 10240 65535
net.ipv4.tcp_fastopen = 3
EOF
  sysctl -q --system || true
fi

echo
echo "Done. The server '$NAME' appears in the panel within a few seconds."
