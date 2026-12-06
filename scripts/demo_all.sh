#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
TMP_BIN="$(mktemp)"
trap 'rm -f "$TMP_BIN"' EXIT
# Use the Go installation selected by PATH for the build and both snapshots.
unset GOROOT
go build -o "$TMP_BIN" ./cmd/go-trust
go run ./scripts/demo "$TMP_BIN"
