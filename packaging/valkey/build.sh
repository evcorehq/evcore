#!/usr/bin/env bash
# Builds the Valkey of the package, for amd64 and arm64, in
# build/valkey/<architecture>. GoReleaser runs it before the packages. It
# needs Docker and git, and does nothing when this version is there already.
#
# usage: packaging/valkey/build.sh
set -euo pipefail

# To ship another version, change these two lines. The commit is the one of
# the tag, so a tag that moves stops the build.
version=9.2.2
commit=c949477343c6fcdd984530d905f8b73f35951da8

# The programs run on every distribution with the C library of this image or a
# later one. packaging/postgresql/build.sh explains the choice.
image=ubuntu:20.04

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
output="$(cd "${here}/../.." && pwd)/build/valkey"
stamp="${version} ${commit} $(cat "${BASH_SOURCE[0]}" "${here}/compile.sh" \
  | sha256sum | cut -d ' ' -f 1)"

if [[ "$(cat "${output}/stamp" 2>/dev/null)" == "${stamp}" ]]; then
  echo "Valkey ${version} is built already"
  exit 0
fi

rm -rf "${output}"
mkdir -p "${output}"
git -c advice.detachedHead=false clone --quiet --depth 1 \
  --branch "${version}" https://github.com/valkey-io/valkey \
  "${output}/source"

if [[ "$(git -C "${output}/source" rev-parse HEAD)" != "${commit}" ]]; then
  echo "the tag of Valkey ${version} is not commit ${commit}" >&2
  exit 1
fi

docker run --rm --network host --volume "${output}:/output" \
  --volume "${here}/compile.sh:/compile.sh:ro" \
  --env "OWNER=$(id -u):$(id -g)" "${image}" bash /compile.sh

rm -rf "${output}/source"
echo "${stamp}" >"${output}/stamp"
