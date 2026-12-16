#!/bin/bash
# Starts everything. Safe to run again.
set -euo pipefail
cd "$(dirname "$0")"
if [ ! -f .env ]; then
  umask 077
  printf 'POSTGRES_PASSWORD=%s\nSHOP_PASSWORD=%s\n' "$(openssl rand -hex 16)" "$(openssl rand -hex 16)" > .env
fi
docker model pull ai/qwen3:8B-Q4_K_M
docker model pull ai/embeddinggemma
docker model configure --context-size 16384 ai/qwen3:8B-Q4_K_M
docker compose up -d --build
