#!/usr/bin/env bash
set -euo pipefail

AGENT_VERSION="${1:-latest}"
INSTALL_DIR="/opt/hostd-agent"
SERVICE_FILE="/etc/systemd/system/hostd-agent.service"

mkdir -p "$INSTALL_DIR"

curl -L "https://github.com/sambhavdwivediofficial/Hostd/releases/download/${AGENT_VERSION}/hostd-agent-linux-amd64" -o "$INSTALL_DIR/hostd-agent"
chmod +x "$INSTALL_DIR/hostd-agent"

cat > "$SERVICE_FILE" <<EOF
[Unit]
Description=HOSTD Agent
After=network.target docker.service
Requires=docker.service

[Service]
ExecStart=$INSTALL_DIR/hostd-agent
Restart=always
RestartSec=5
EnvironmentFile=$INSTALL_DIR/.env

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable hostd-agent
systemctl restart hostd-agent

systemctl status hostd-agent --no-pager
