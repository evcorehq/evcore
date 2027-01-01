#!/bin/sh
# Runs a program of the PostgreSQL of the distribution for the database of
# EVCore, such as "postgresql psql". "postgresql version" prints the major
# version. Each major version has its own programs and its own data format. So
# this takes the newest version that has data of EVCore and is on this host, or
# else the newest one on this host. The service and evcore-setup use it.
set -eu

oldest=16
data=/var/opt/evcore/postgresql

# programs prints the folder with the programs of a major version: the one of
# Debian, the one of the PostgreSQL project, or the one of Red Hat.
programs() {
  for folder in "/usr/lib/postgresql/$1/bin" "/usr/pgsql-$1/bin" /usr/bin; do
    if [ -x "${folder}/postgres" ]; then
      case "$("${folder}/postgres" --version)" in
        "postgres (PostgreSQL) $1"[!0-9]*) echo "${folder}"; return ;;
      esac
    fi
  done
  return 1
}

version=
candidate=99
while [ "${candidate}" -ge "${oldest}" ]; do
  if folder="$(programs "${candidate}")"; then
    : "${version:=${candidate}}"
    if [ -d "${data}/${candidate}" ]; then
      version="${candidate}"
      break
    fi
  fi
  candidate=$((candidate - 1))
done

if [ -z "${version}" ]; then
  echo "no PostgreSQL ${oldest} or later on this host" >&2
  exit 1
fi

program="$1"
shift

case "${program}" in
  version) echo "${version}" ;;
  # The folder of the data has the version in its name.
  postgres) exec "$(programs "${version}")/postgres" -D "${data}/${version}" "$@" ;;
  *) exec "$(programs "${version}")/${program}" "$@" ;;
esac
