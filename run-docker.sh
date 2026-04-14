#!/bin/sh
set -eu

DEV="${DEV:-false}"
ACTION="${1:-up}"

if [ "$ACTION" != "down" ] && [ ! -f ".env" ]; then
  echo "Arquivo .env nao encontrado."
  echo "Crie um .env na raiz com:"
  echo "FOOTBALL_DATA_API_TOKEN=seu_token_aqui"
  exit 1
fi

case "$ACTION" in
  up)
    if [ "$DEV" = "true" ]; then
      echo "Subindo projeto em modo dev..."
      docker compose -f docker-compose.dev.yml up --build
    else
      echo "Subindo projeto em modo producao..."
      docker compose up --build
    fi
    ;;
  down)
    if [ "$DEV" = "true" ]; then
      echo "Parando containers do modo dev..."
      docker compose -f docker-compose.dev.yml down
    else
      echo "Parando containers do modo producao..."
      docker compose down
    fi
    ;;
  *)
    echo "Acao invalida: $ACTION"
    echo "Uso:"
    echo "DEV=true ./run-docker.sh up"
    echo "DEV=false ./run-docker.sh up"
    echo "DEV=true ./run-docker.sh down"
    echo "DEV=false ./run-docker.sh down"
    exit 1
    ;;
esac
