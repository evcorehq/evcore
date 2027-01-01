#!/bin/sh
# Runs after dpkg or rpm removed the files. The settings stay after a
# removal; "dpkg --purge" deletes them. The database always stays, in
# /var/opt/evcore: only the operator can delete charging data.
set -eu

case "${1:-}" in
  remove | 0)
    if [ -d /run/systemd/system ]; then
      systemctl daemon-reload
    fi
    if command -v semodule >/dev/null && selinuxenabled; then
      semodule -r evcore || true
    fi
    ;;
  purge)
    rm -rf /etc/evcore /var/lib/evcore \
      /etc/systemd/system/evcore-csms.service.d/station-authority.conf
    ;;
esac
