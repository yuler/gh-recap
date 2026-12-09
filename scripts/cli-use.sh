#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd -P)"
cmd="${1:-}"

recap_installed() {
  gh extension list | awk -F '\t' '$1 == "gh recap" { found=1 } END { exit !found }'
}

remove_recap() {
  if recap_installed; then
    gh extension remove gh-recap
  fi
}

status() {
  local line repo version
  line="$(gh extension list | awk -F '\t' '$1 == "gh recap" { print; exit }')"
  if [ -z "${line}" ]; then
    echo "missing"
    exit 1
  fi
  repo="$(printf '%s\n' "${line}" | awk -F '\t' '{ print $2 }')"
  version="$(printf '%s\n' "${line}" | awk -F '\t' '{ print $3 }')"
  if [ -z "${repo}" ]; then
    echo "local"
  else
    echo "production ${repo} ${version}"
  fi
  printf '%s\n' "${line}"
}

use_local() {
  local ext_root="${XDG_DATA_HOME:-$HOME/.local/share}/gh/extensions"
  mkdir -p "${ext_root}"
  if [ ! -x "${ROOT}/gh-recap" ]; then
    echo "gh-recap binary missing at ${ROOT}/gh-recap" >&2
    exit 1
  fi
  remove_recap
  rm -rf "${ext_root}/gh-recap"
  ln -sfn "${ROOT}" "${ext_root}/gh-recap"
  status
}

use_prod() {
  remove_recap
  gh extension install yuler/gh-recap
  status
}

case "${cmd}" in
  status) status ;;
  local) use_local ;;
  prod) use_prod ;;
  *)
    echo "usage: $0 {status|local|prod}" >&2
    exit 2
    ;;
esac
