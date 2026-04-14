#!/bin/sh
set -eu

if [ "${DEBUG:-false}" = "true" ] || [ "${DEBUG:-false}" = "1" ]; then
  echo "[DEBUG] iniciando redis interno"
fi
redis-server --daemonize yes

if [ "${DEBUG:-false}" = "true" ] || [ "${DEBUG:-false}" = "1" ]; then
  echo "[DEBUG] iniciando aplicacao"
fi
exec /app/server
