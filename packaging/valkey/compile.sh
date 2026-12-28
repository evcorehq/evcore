#!/usr/bin/env bash
# Compiles Valkey for each architecture. build.sh runs it in a container, with
# the source in /output/source.
set -euo pipefail

# The C library of the oldest distribution that the package supports.
newest_glibc=2.34

# The files belong to the user who builds, also after a failure.
trap 'chown -R "${OWNER}" /output' EXIT

export DEBIAN_FRONTEND=noninteractive
apt-get update -qq
apt-get install -qq -y --no-install-recommends gcc-aarch64-linux-gnu \
  gcc-x86-64-linux-gnu libc6-dev-amd64-cross libc6-dev-arm64-cross make \
  >/dev/null

compile() {
  local host="$2" folder="/output/$1"
  local log="/output/$1.log" build="/tmp/$1"

  cp -R /output/source "${build}"

  # The package has no other library than the C library, so TLS, systemd and
  # jemalloc are out. Only this host connects, through a socket.
  if ! make -C "${build}/src" -j"$(nproc)" CC="${host}-gcc" \
    AR="${host}-ar" RANLIB="${host}-ranlib" OPTIMIZATION=-O2 MALLOC=libc \
    BUILD_TLS=no USE_SYSTEMD=no valkey-server valkey-cli >"${log}" 2>&1; then
    tail -n 40 "${log}" >&2
    return 1
  fi

  mkdir -p "${folder}/bin"
  cp "${build}/COPYING" "${folder}/COPYING"

  local program
  for program in valkey-server valkey-cli; do
    "${host}-strip" --strip-unneeded -o "${folder}/bin/${program}" \
      "${build}/src/${program}"
    check_libraries "${host}" "${folder}/bin/${program}"
  done
  rm "${log}"
}

# check_libraries fails when a program needs a newer C library.
check_libraries() {
  local newest
  newest="$("$1-objdump" -T "$2" | sed -n 's/.*GLIBC_\([0-9.]*\).*/\1/p' \
    | sort -V | tail -n 1)"
  if [[ "$(printf '%s\n' "${newest}" "${newest_glibc}" | sort -V \
    | tail -n 1)" != "${newest_glibc}" ]]; then
    echo "$2 needs glibc ${newest}, later than ${newest_glibc}" >&2
    return 1
  fi
}

compile amd64 x86_64-linux-gnu &
amd64=$!
compile arm64 aarch64-linux-gnu &
arm64=$!
wait "${amd64}"
wait "${arm64}"
