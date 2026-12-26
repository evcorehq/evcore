#!/usr/bin/env bash
# Fails when there is a later release of Keycloak, or of the Java that runs it,
# than the ones that build.sh ships. Most of these releases fix security
# problems.
#
# usage: packaging/keycloak/check-version.sh
set -euo pipefail

build="$(dirname "${BASH_SOURCE[0]}")/build.sh"
status=0

# compare <name> <our version> <every version, one on each line>
compare() {
  local latest
  latest="$(sort -V <<<"$3" | tail -n 1)"

  if [[ -z "${latest}" ]]; then
    echo "no release of $1 found" >&2
    status=1
  elif [[ "${latest}" != "$2" ]]; then
    echo "$1 ${latest} is out, and the package has $2." \
      "Change packaging/keycloak/build.sh and release evcore." >&2
    status=1
  else
    echo "$1 $2 is the latest release"
  fi
}

compare Keycloak "$(sed -n 's/^version=//p' "${build}")" \
  "$(git ls-remote --tags https://github.com/keycloak/keycloak \
    | sed -n 's|.*refs/tags/\([0-9]*\.[0-9]*\.[0-9]*\)$|\1|p')"

java="$(sed -n 's/^java=//p' "${build}")"
compare "Java ${java%%.*}" "${java}" \
  "$(git ls-remote --tags https://github.com/adoptium/temurin25-binaries \
    "jdk-${java%%.*}*" | sed -n 's|.*refs/tags/jdk-\([0-9.]*+[0-9]*\)$|\1|p')"

exit "${status}"
