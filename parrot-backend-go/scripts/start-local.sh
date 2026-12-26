#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

if [[ ! -f .env ]]; then
  cp .env.example .env
  echo "已从 .env.example 生成 .env"
fi

set -a
# shellcheck disable=SC1091
source .env
set +a

mkdir -p "${UPLOAD_DIR:-./uploads}"

echo "启动 user-service / voice-service / dubbing-service / gateway ..."
go run ./cmd/user-service &
USER_PID=$!
go run ./cmd/voice-service &
VOICE_PID=$!
go run ./cmd/dubbing-service &
DUBBING_PID=$!
sleep 2
go run ./cmd/server &
GATEWAY_PID=$!

cleanup() {
  kill "$USER_PID" "$VOICE_PID" "$DUBBING_PID" "$GATEWAY_PID" 2>/dev/null || true
}
trap cleanup EXIT INT TERM

echo "网关: http://localhost:${PORT:-3000}"
wait
