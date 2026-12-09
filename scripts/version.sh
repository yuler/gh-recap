#!/usr/bin/env bash
set -euo pipefail
git describe --tags --always --dirty 2>/dev/null || echo dev
