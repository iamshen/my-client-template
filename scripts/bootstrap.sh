#!/usr/bin/env bash
set -euo pipefail
cd -- "$(dirname -- "$0")/.."
export CGO_ENABLED=0 GOPROXY=off
exec go run ./scripts/bootstrap.go "$@"
