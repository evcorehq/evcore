#!/usr/bin/env bash
# Fails when Valkey has a later release of the major version that build.sh
# ships. Many of these releases fix security problems.
#
# usage: packaging/valkey/check-version.sh
set -euo pipefail

ours="$(sed -n 's/^version=//p' "$(dirname "${BASH_SOURCE[0]}")/build.sh")"
latest="$(git ls-remote --tags https://github.com/valkey-io/valkey \
  "${ours%%.*}.*" | sed -n 's|.*refs/tags/\([0-9]*\.[0-9]*\.[0-9]*\)$|\1|p' \
  | sort -V | tail -n 1)"

if [[ -z "${latest}" ]]; then
  echo "no release of Valkey ${ours%%.*} found" >&2
  exit 1
fi

if [[ "${latest}" != "${ours}" ]]; then
  echo "Valkey ${latest} is out, and the package has ${ours}." \
    "Change packaging/valkey/build.sh and release evcore." >&2
  exit 1
fi

echo "Valkey ${ours} is the latest release"
