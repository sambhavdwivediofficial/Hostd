#!/usr/bin/env bash
set -euo pipefail

CONTROL_PLANE_URL=""
SERVER_ID=""
SHARED_SECRET=""
REPO_URL="https://github.com/sambhavdwivediofficial/Hostd.git"
INSTALL_DIR="/opt/hostd-agent"
SERVICE_FILE="/etc/systemd/system/hostd-agent.service"

while [[ $# -gt 0 ]]; do
  case "$1" in
    --control-plane-url) CONTROL_PLANE_URL="$2"; shift 2 ;;
    --server-id) SERVER_ID="$2"; shift 2 ;;
    --shared-secret) SHARED_SECRET="$2"; shift 2 ;;
    *) shift ;;
  esac
done

if [ -z "$CONTROL_PLANE_URL" ] || [ -z "$SERVER_ID" ] || [ -z "$SHARED_SECRET" ]; then
  echo "usage: install-agent.sh --control-plane-url <url> --server-id <id> --shared-secret <secret>"
  exit 1
fi

if ! command -v docker >/dev/null; then
  curl -fsSL https://get.docker.com | sh
fi

if ! command -v go >/dev/null; then
  curl -fsSL https://go.dev/dl/go1.23.4.linux-amd64.tar.gz -o /tmp/go.tar.gz
  tar -C /usr/local -xzf /tmp/go.tar.gz
  ln -sf /usr/local/go/bin/go /usr/local/bin/go
fi

mkdir -p "$INSTALL_DIR"
rm -rf "$INSTALL_DIR/src"
git clone --depth 1 "$REPO_URL" "$INSTALL_DIR/src"

cd "$INSTALL_DIR/src/agent"
go build -o "$INSTALL_DIR/hostd-agent" ./cmd/agent

cat > "$SERVICE_FILE" <<EOF
[Unit]
Description=HOSTD Agent
After=network.target docker.service
Requires=docker.service

[Service]
WorkingDirectory=$INSTALL_DIR
Environment=CONTROL_PLANE_URL=$CONTROL_PLANE_URL
Environment=AGENT_SERVER_ID=$SERVER_ID
Environment=AGENT_SHARED_SECRET=$SHARED_SECRET
ExecStart=$INSTALL_DIR/hostd-agent
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable hostd-agent
systemctl restart hostd-agent

systemctl status hostd-agent --no-pager
