#!/usr/bin/env bash
# Builds the PostgreSQL of the package, for amd64 and arm64, in
# build/postgresql/<architecture>. GoReleaser runs it before the packages. It
# needs Docker and git, and does nothing when this version is there already.
#
# usage: packaging/postgresql/build.sh
set -euo pipefail

# To ship another version, change these two lines. The commit is the one of
# the tag, so a tag that moves stops the build.
version=19.0
commit=5c839a2a08b9b87a349be97371fac6c5a2873b10

# The programs run on every distribution with the C library of this image or a
# later one. Rocky Linux 9, the oldest one supported, has 2.34, and compile.sh
# checks that nothing needs more. Ubuntu 22.04 has 2.35, which is too new.
image=ubuntu:20.04

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
output="$(cd "${here}/../.." && pwd)/build/postgresql"
stamp="${version} ${commit} $(cat "${BASH_SOURCE[0]}" "${here}/compile.sh" \
  | sha256sum | cut -d ' ' -f 1)"

if [[ "$(cat "${output}/stamp" 2>/dev/null)" == "${stamp}" ]]; then
  echo "PostgreSQL ${version} is built already"
  exit 0
fi

rm -rf "${output}"
mkdir -p "${output}"
git -c advice.detachedHead=false clone --quiet --depth 1 \
  --branch "REL_${version//./_}" https://github.com/postgres/postgres \
  "${output}/source"

if [[ "$(git -C "${output}/source" rev-parse HEAD)" != "${commit}" ]]; then
  echo "the tag of PostgreSQL ${version} is not commit ${commit}" >&2
  exit 1
fi

docker run --rm --network host --volume "${output}:/output" \
  --volume "${here}/compile.sh:/compile.sh:ro" \
  --env "OWNER=$(id -u):$(id -g)" "${image}" bash /compile.sh

rm -rf "${output}/source"
echo "${stamp}" >"${output}/stamp"
