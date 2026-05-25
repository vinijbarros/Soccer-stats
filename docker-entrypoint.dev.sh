#!/bin/sh
set -eu

cd /app

redis-server --daemonize yes

if [ ! -x "/app/frontend/node_modules/.bin/vite" ]; then
  echo "[DEBUG] instalando dependencias do frontend"
  cd /app/frontend
  npm install
  cd /app
fi

echo "[DEBUG] gerando build do frontend"
cd /app/frontend
npm run build
cd /app

echo "[DEBUG] iniciando servidor Go em modo dev"
exec go run ./cmd/server
