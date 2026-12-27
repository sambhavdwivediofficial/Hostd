#!/usr/bin/env bash
set -euo pipefail

git pull origin main

docker-compose pull
docker-compose build

docker-compose up -d

docker-compose ps
