#!/usr/bin/env bash
set -euo pipefail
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
