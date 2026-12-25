#!/usr/bin/env bash
# Compiles PostgreSQL for each architecture. build.sh runs it in a container,
# with the source in /output/source.
set -euo pipefail

prefix=/opt/evcore/embedded/postgresql
# The C library of the oldest distribution that the package supports.
newest_glibc=2.34

# The files belong to the user who builds, also after a failure.
trap 'chown -R "${OWNER}" /output' EXIT

export DEBIAN_FRONTEND=noninteractive
apt-get update -qq
apt-get install -qq -y --no-install-recommends bison file flex \
  gcc-aarch64-linux-gnu gcc-x86-64-linux-gnu libc6-dev-amd64-cross \
  libc6-dev-arm64-cross make perl >/dev/null

compile() {
  local host="$2" folder="/output/$1"
  local log="/output/$1.log" build="/tmp/$1"

  mkdir "${build}"
  cd "${build}"

  # The package has no other library than the C library. So these are out:
  # - icu: the sort order C.UTF-8 is built in, and never changes.
  # - openssl: only this host connects, through a socket.
  # - readline and zlib: only psql and compressed dumps use them.
  # zic makes the time zones, and has to run on this machine.
  # configure cannot run a program of another architecture, and then assumes
  # that the linker lacks these two options. It has both.
  if ! {
    ZIC=/usr/sbin/zic /output/source/configure --prefix="${prefix}" \
      --build="$(gcc_machine)" --host="${host}" CC="${host}-gcc" \
      --without-icu --without-readline --without-zlib \
      pgac_cv_prog_cc_LDFLAGS_EX_BE__Wl___export_dynamic=yes \
      pgac_cv_prog_cc_LDFLAGS__Wl___as_needed=yes
    make -j"$(nproc)"
    make install DESTDIR="${build}/root"
  } >"${log}" 2>&1; then
    tail -n 40 "${log}" >&2
    return 1
  fi

  mv "${build}/root${prefix}" "${folder}"
  # Only a compiler needs these.
  rm -rf "${folder}/include" "${folder}/lib/pgxs" "${folder}/lib/pkgconfig" \
    "${folder}"/lib/*.a
  cp /output/source/COPYRIGHT "${folder}/COPYRIGHT"

  local program
  while read -r program; do
    "${host}-strip" --strip-unneeded "${program}"
    check_libraries "${host}" "${program}"
  done < <(find "${folder}/bin" "${folder}/lib" -type f -exec file {} + \
    | sed -n 's/: *ELF .*//p')
  check_symbols "${host}" "${folder}/bin/postgres"
  rm "${log}"
}

gcc_machine() { echo "$(uname -m)-linux-gnu"; }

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

# check_symbols fails when postgres hides its symbols from its extensions.
check_symbols() {
  if ! "$1-objdump" -T "$2" | grep -w CurrentMemoryContext >/dev/null; then
    echo "$2 does not export the symbols that its extensions need" >&2
    return 1
  fi
}

compile amd64 x86_64-linux-gnu &
amd64=$!
compile arm64 aarch64-linux-gnu &
arm64=$!
wait "${amd64}"
wait "${arm64}"
