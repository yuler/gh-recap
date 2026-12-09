#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd -P)"
if gh extension list | awk -F '\t' '$1 == "gh recap" { found=1 } END { exit !found }'; then
  gh extension remove gh-recap
fi
gh extension install yuler/gh-recap
exec "${ROOT}/scripts/cli-use-status.sh"
