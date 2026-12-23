#!/usr/bin/env bash
set -euo pipefail

command -v docker >/dev/null || { echo "Docker is required"; exit 1; }
command -v docker-compose >/dev/null || { echo "Docker Compose is required"; exit 1; }
command -v go >/dev/null || { echo "Go is required"; exit 1; }
command -v node >/dev/null || { echo "Node.js is required"; exit 1; }

if [ ! -f .env ]; then
  cp .env.example .env
  echo "Created .env from .env.example"
fi

docker-compose pull
docker-compose build

echo "Setup complete. Run 'make dev' to start HOSTD."
