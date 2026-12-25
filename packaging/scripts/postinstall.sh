#!/bin/sh
# Runs after dpkg or rpm unpacks the package, on an install and an upgrade.
set -eu

# dpkg also calls this script to undo a failed removal or upgrade.
case "${1:-}" in
  abort-*) exit 0 ;;
esac

settings=/etc/evcore/evcore.env
# This file tells an upgrade from an install. The removal deletes it.
installed=/var/lib/evcore/installed

if ! getent passwd evcore >/dev/null; then
  useradd --system --user-group --no-create-home --home-dir /nonexistent \
    --shell /usr/sbin/nologin evcore
fi

# The settings file holds a secret, so it is made here and never replaced.
if [ ! -e "${settings}" ]; then
  mkdir -p /etc/evcore
  token="$(od -An -N32 -tx1 /dev/urandom | tr -d ' \n')"
  (
    umask 077
    sed "s/^OCPP_API_TOKEN=\"\"$/OCPP_API_TOKEN=\"${token}\"/" \
      /usr/share/evcore/evcore.env >"${settings}.new"
  )
  chown root:evcore "${settings}.new"
  chmod 0640 "${settings}.new"
  mv "${settings}.new" "${settings}"
fi

if [ -e "${installed}" ]; then
  if [ -d /run/systemd/system ]; then
    systemctl daemon-reload
    systemctl try-restart evcore.target
  fi
  exit 0
fi

mkdir -p /var/lib/evcore
: >"${installed}"

# A host without PostgreSQL is not a failed install: evcore-setup says what to
# do next.
evcore-setup || true
