#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
exec env CGO_ENABLED=0 GOPROXY=off go run "${SCRIPT_DIR}/create_app.go" "$@"
