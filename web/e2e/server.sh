#!/bin/sh
set -eu
cd ..
tmp=$(mktemp -d)
cleanup() {
  if [ -n "${pid:-}" ]; then
    kill "$pid" 2>/dev/null || true
    wait "$pid" || true
  fi
  rm -r -- "$tmp"
}
trap cleanup EXIT
trap 'exit 0' INT TERM
go build -o "$tmp/weeklyreport" .
DATA_DIR="$tmp/data" LISTEN_ADDR=127.0.0.1:34894 GIN_MODE=release "$tmp/weeklyreport" &
pid=$!
wait "$pid"
