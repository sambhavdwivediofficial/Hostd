#!/usr/bin/env bash
set -euo pipefail

git pull origin main

docker-compose pull
docker-compose build

docker-compose run --rm control-plane /app/control-plane migrate up

docker-compose up -d

docker-compose ps
