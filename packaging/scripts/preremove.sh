#!/bin/sh
# Runs before dpkg or rpm removes the files. dpkg passes "remove" and rpm
# passes 0 for a removal. An upgrade does nothing here.
set -eu

case "${1:-}" in
  remove | 0)
    if [ -d /run/systemd/system ]; then
      systemctl disable --quiet --now evcore.target \
        evcore-ocpp-gateway-tls.service \
        evcore-ocpp-gateway.service evcore-csms.service evcore-ocpp.service \
        evcore-keycloak.service evcore-queue.service \
        evcore-postgresql.service
    fi
    rm -f /var/lib/evcore/installed
    ;;
esac
