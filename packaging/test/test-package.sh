#!/usr/bin/env bash
# Tests a package on a clean host: a container with systemd. It needs Docker
# and Go.
#
# usage: packaging/test/test-package.sh <package file> <evcore-ocpp package file> [base image]
set -euo pipefail

if [[ $# -lt 2 || $# -gt 3 ]]; then
  echo "usage: packaging/test/test-package.sh <package file> <evcore-ocpp package file> [base image]" >&2
  exit 2
fi

package="$1"
engine="$2"
folder="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

case "${package}" in
  *.deb) format=deb base="${3:-debian:13}" ;;
  *.rpm) format=rpm base="${3:-rockylinux/rockylinux:9}" ;;
  *) echo "not a .deb or .rpm file: ${package}" >&2; exit 2 ;;
esac

image="evcore-package-test:${format}"
docker build --tag "${image}" --build-arg "BASE=${base}" \
  --file "${folder}/${format}.Dockerfile" "${folder}"

tools="$(mktemp -d)"
trap 'rm -rf "${tools}"' EXIT
"${folder}/make-tools.sh" "${tools}"

# systemd needs a writable cgroup tree and its own /run.
container="$(docker run --detach --privileged --tmpfs /run --tmpfs /tmp \
  "${image}")"
trap 'docker rm --force "${container}" >/dev/null; rm -rf "${tools}"' EXIT

docker cp "${package}" "${container}:/root/evcore.${format}"
docker cp "${engine}" "${container}:/root/ocpp.${format}"
docker cp "${tools}" "${container}:/root/tools"
docker cp "${folder}/check-install.sh" "${container}:/root/check-install.sh"

for _ in $(seq 60); do
  state="$(docker exec "${container}" systemctl is-system-running 2>/dev/null || true)"
  [[ "${state}" == running || "${state}" == degraded ]] && break
  sleep 1
done

docker exec "${container}" \
  bash /root/check-install.sh "/root/evcore.${format}" "/root/ocpp.${format}" /root/tools
