#!/bin/sh
# evcore-csms runs a command of the CSMS on the database in the settings, as
# the system user "evcore": sudo evcore-csms token list
set -eu

settings=/etc/evcore/evcore.env

if [ "$(id -u)" -ne 0 ]; then
  echo "evcore-csms: run it as root: sudo evcore-csms" >&2
  exit 1
fi

# Without a command the program would serve, next to the service.
if [ "$#" -eq 0 ]; then
  set -- help
fi

OCPP_DATABASE_URL="$(sed -n \
  's/^OCPP_DATABASE_URL="\{0,1\}\([^"]*\)"\{0,1\}$/\1/p' "${settings}" \
  | tail -n 1)"
export OCPP_DATABASE_URL

exec runuser -u evcore -- /usr/lib/evcore/csms "$@"
