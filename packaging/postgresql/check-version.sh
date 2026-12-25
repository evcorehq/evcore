#!/usr/bin/env bash
# Fails when PostgreSQL has a later release of the major version that
# build.sh ships. Most of these releases fix security problems.
#
# usage: packaging/postgresql/check-version.sh
set -euo pipefail

ours="$(sed -n 's/^version=//p' "$(dirname "${BASH_SOURCE[0]}")/build.sh")"
latest="$(git ls-remote --tags https://github.com/postgres/postgres \
  "REL_${ours%.*}_*" | sed -n 's|.*refs/tags/REL_\([0-9]*\)_\([0-9]*\)$|\1.\2|p' \
  | sort -V | tail -n 1)"

if [[ -z "${latest}" ]]; then
  echo "no release of PostgreSQL ${ours%.*} found" >&2
  exit 1
fi

if [[ "${latest}" != "${ours}" ]]; then
  echo "PostgreSQL ${latest} is out, and the package has ${ours}." \
    "Change packaging/postgresql/build.sh and release evcore." >&2
  exit 1
fi

echo "PostgreSQL ${ours} is the latest release"
