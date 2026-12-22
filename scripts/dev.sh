#!/usr/bin/env bash
set -euo pipefail

mise run build
api_pid=""
frontend_pid=""
cleanup() {
  trap - EXIT INT TERM
  if [[ -n "$api_pid" ]]; then kill "$api_pid" 2>/dev/null || true; fi
  if [[ -n "$frontend_pid" ]]; then kill "$frontend_pid" 2>/dev/null || true; fi
  wait 2>/dev/null || true
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

PORT=8080 ./build/registratura &
api_pid=$!
vite --host 127.0.0.1 &
frontend_pid=$!
wait -n "$api_pid" "$frontend_pid"
