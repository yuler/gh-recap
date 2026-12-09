#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd -P)"
cd "${ROOT}"
VERSION="$("${ROOT}/scripts/version.sh")"
exec go run -ldflags "-X main.Version=${VERSION}" . "$@"
