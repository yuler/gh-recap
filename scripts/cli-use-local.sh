#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd -P)"
EXT_ROOT="${XDG_DATA_HOME:-$HOME/.local/share}/gh/extensions"
mkdir -p "${EXT_ROOT}"
if [ ! -x "${ROOT}/gh-recap" ]; then
  echo "gh-recap binary missing at ${ROOT}/gh-recap" >&2
  exit 1
fi
if gh extension list | awk -F '\t' '$1 == "gh recap" { found=1 } END { exit !found }'; then
  gh extension remove gh-recap
fi
rm -rf "${EXT_ROOT}/gh-recap"
ln -sfn "${ROOT}" "${EXT_ROOT}/gh-recap"
exec "${ROOT}/scripts/cli-use-status.sh"
