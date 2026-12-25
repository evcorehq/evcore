#!/bin/sh
# evcore-setup makes EVCore ready for stations. It creates the database on
# the PostgreSQL of this host, then starts the core, the gateway and the CSMS.
# The install of the package runs it. Run it again after you install
# PostgreSQL or change /etc/evcore/evcore.env: it keeps what exists.
set -eu

settings=/etc/evcore/evcore.env
template=/usr/share/evcore/evcore.env
socket=/var/run/postgresql
minimum=190000

fail() {
  echo "evcore-setup: $*" >&2
  exit 1
}

# query runs one SQL statement as the administrator of PostgreSQL.
query() {
  runuser -u postgres -- \
    psql -h "${socket}" -d postgres -XtAq -v ON_ERROR_STOP=1 -c "$1"
}

create_database() {
  version="$(query 'SHOW server_version_num' 2>/dev/null)" || fail \
    "no PostgreSQL answers on this host. Install and start PostgreSQL 19," \
    "or set OCPP_DATABASE_URL in ${settings}. Then run: sudo evcore-setup"

  if [ "${version}" -lt "${minimum}" ]; then
    fail "the PostgreSQL of this host is too old: EVCore needs version" \
      "19 or later. Upgrade it, or set OCPP_DATABASE_URL in ${settings}." \
      "Then run: sudo evcore-setup"
  fi

  if [ -z "$(query "SELECT 1 FROM pg_roles WHERE rolname = 'evcore'")" ]; then
    query 'CREATE ROLE evcore LOGIN'
  fi

  if [ -z "$(query "SELECT 1 FROM pg_database WHERE datname = 'evcore'")" ]; then
    query 'CREATE DATABASE evcore OWNER evcore'
  fi
}

# setting prints the value of one line of the settings file, without quotes.
setting() {
  sed -n "s/^$1=\"\{0,1\}\([^\"]*\)\"\{0,1\}\$/\1/p" "${settings}" | tail -n 1
}

core_serves() {
  OCPP_API_LISTEN_ADDRESS="$(setting OCPP_API_LISTEN_ADDRESS)" \
    OCPP_API_TLS_CERT_FILE="$(setting OCPP_API_TLS_CERT_FILE)" \
    /usr/lib/evcore/ocpp healthcheck >/dev/null 2>&1
}

start_services() {
  systemctl daemon-reload
  # Only the first run enables the services, so a service that the operator
  # disabled stays disabled.
  if ! systemctl is-enabled --quiet evcore.target 2>/dev/null; then
    systemctl enable --quiet evcore.target evcore-ocpp.service \
      evcore-ocpp-gateway.service evcore-csms.service
  fi
  systemctl restart evcore.target

  tries=30
  until core_serves; do
    tries=$((tries - 1))
    if [ "${tries}" -eq 0 ]; then
      fail "the core does not serve yet. See: journalctl -u evcore-ocpp"
    fi
    sleep 1
  done

  for service in evcore-ocpp-gateway evcore-csms; do
    if systemctl is-enabled --quiet "${service}.service"; then
      systemctl is-active --quiet "${service}.service" || fail \
        "${service} does not run. See: journalctl -u ${service}"
    fi
  done
}

[ "$(id -u)" -eq 0 ] || fail "run it as root: sudo evcore-setup"

# PostgreSQL's user cannot read every folder that root can.
cd /

# A database URL that somebody changed points to a database of their own.
if grep -qxF "$(grep '^OCPP_DATABASE_URL=' "${template}")" "${settings}"; then
  create_database
fi

if [ ! -d /run/systemd/system ]; then
  fail "systemd does not run here, so start the programs in /usr/lib/evcore yourself"
fi

start_services

cat <<TEXT
EVCore runs. Its settings are in ${settings}.
Create a station and a token, and it can charge at
ws://<this host>:9000/<station id>, the default address. See
https://github.com/evcorehq/evcore#first-charge
TEXT
