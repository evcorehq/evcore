#!/usr/bin/env bash
# Builds the packages of the OCPP engine at the version that backend/go.mod pins.
# The package evcore depends on them. It needs Go, git and GoReleaser.
#
# usage: packaging/build-ocpp.sh <folder for the packages>
set -euo pipefail

mkdir -p "$1"
out="$(cd "$1" && pwd)"
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

# A version is a tag, or ends with the first 12 digits of a commit.
version="$(go -C "${root}/backend" list -m -f '{{.Version}}' github.com/evcorehq/ocpp)"
if [[ "${version}" =~ [-.][0-9]{14}-([0-9a-f]{12})$ ]]; then
  version="${BASH_REMATCH[1]}"
fi

source="$(mktemp -d)"
trap 'rm -rf "${source}"' EXIT
git clone --quiet https://github.com/evcorehq/ocpp "${source}"
git -C "${source}" checkout --quiet "${version}"
# The Linux packages need no program for another system.
sed -i '/^      - \(darwin\|windows\)$/d' "${source}/.goreleaser.yaml"

(cd "${source}" && goreleaser release --snapshot --clean --skip=sign,docker)
cp "${source}"/dist/evcore-ocpp_*.deb "${source}"/dist/evcore-ocpp_*.rpm "${out}"
