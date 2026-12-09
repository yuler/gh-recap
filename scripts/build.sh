#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd -P)"
cd "${ROOT}"
VERSION="$("${ROOT}/scripts/version.sh")"
exec go build -ldflags "-X main.Version=${VERSION}" -o gh-recap .
