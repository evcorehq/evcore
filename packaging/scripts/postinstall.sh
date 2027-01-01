#!/bin/sh
# Runs after dpkg or rpm unpacks the package, on an install and an upgrade.
set -eu

# dpkg also calls this script to undo a failed removal or upgrade.
case "${1:-}" in
  abort-*) exit 0 ;;
  # The distribution upgraded PostgreSQL, or somebody the package
  # evcore-ocpp, so run the new version.
  triggered)
    if [ -d /run/systemd/system ]; then
      case "$2" in
        *postgres*) systemctl try-restart evcore-postgresql.service ;;
      esac
      case "$2" in
        */usr/bin/ocpp*)
          systemctl try-restart evcore-ocpp.service evcore-ocpp-gateway.service
          ;;
      esac
    fi
    exit 0
    ;;
esac

settings=/etc/evcore/evcore.env
# This file tells an upgrade from an install. The removal deletes it.
installed=/var/lib/evcore/installed

# PostgreSQL has a user of its own, so that no other service reads its data.
for user in evcore evcore-postgres; do
  if ! getent passwd "${user}" >/dev/null; then
    useradd --system --user-group --no-create-home --home-dir /nonexistent \
      --shell /usr/sbin/nologin "${user}"
  fi
done

# Red Hat has SELinux on. The module lets PostgreSQL use the folders of EVCore, and
# has the labels of the programs.
if command -v semodule >/dev/null && selinuxenabled; then
  semodule -i /usr/share/evcore/evcore.cil \
    || echo "evcore: SELinux does not accept /usr/share/evcore/evcore.cil" >&2
  restorecon -R /usr/lib/evcore
fi

random() { od -An -N32 -tx1 /dev/urandom | tr -d ' \n'; }

# The settings file holds a secret, so it is made here and never replaced.
if [ ! -e "${settings}" ]; then
  mkdir -p /etc/evcore
  (
    umask 077
    sed "s/^OCPP_API_TOKEN=\"\"$/OCPP_API_TOKEN=\"$(random)\"/" \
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

# A service that does not start is not a failed install: evcore-setup says
# what to do next. The package evcore-zitadel runs evcore-setup too, once it is
# complete.
EVCORE_WITHOUT_ZITADEL=yes evcore-setup || true
