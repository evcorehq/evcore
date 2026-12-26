#!/bin/sh
# evcore-setup makes EVCore ready for stations. It starts the PostgreSQL of
# the package, creates the database, then starts the core, the gateway and the
# CSMS. The install of the package runs it. Run it again after you change
# OCPP_DATABASE_URL in /etc/evcore/evcore.env: it keeps what exists.
set -eu

settings=/etc/evcore/evcore.env
template=/usr/share/evcore/evcore.env
programs=/opt/evcore/embedded/postgresql/bin
data=/var/opt/evcore/postgresql
socket=/run/evcore-postgresql

fail() {
  echo "evcore-setup: $*" >&2
  exit 1
}

as_postgres() { runuser -u evcore-postgres -- "$@"; }

# query runs one SQL statement as the administrator of PostgreSQL.
query() {
  as_postgres "${programs}/psql" -h "${socket}" -d postgres \
    -XtAq -v ON_ERROR_STOP=1 -c "$1"
}

# start_postgresql starts the PostgreSQL of the package and creates what is
# missing. The folder has the major version in its name, because each one has
# its own data format.
start_postgresql() {
  mkdir -p "${data%/*}"
  install -d -m 0700 -o evcore-postgres -g evcore-postgres "${data}"

  if ! as_postgres test -s "${data}/19/PG_VERSION"; then
    as_postgres "${programs}/initdb" -D "${data}/19" --auth=peer \
      --encoding=UTF8 --locale=C --locale-provider=builtin \
      --builtin-locale=C.UTF-8 >/dev/null
  fi

  systemctl enable --quiet evcore-postgresql.service
  systemctl start evcore-postgresql.service || fail \
    "PostgreSQL does not start. See: journalctl -u evcore-postgresql"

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

# The user of PostgreSQL cannot read every folder that root can.
cd /

if [ ! -d /run/systemd/system ]; then
  fail "systemd does not run here, so start the programs in /usr/lib/evcore yourself"
fi

systemctl daemon-reload

# A database URL that somebody changed points to a database of their own.
if grep -qxF "$(grep '^OCPP_DATABASE_URL=' "${template}")" "${settings}"; then
  start_postgresql
else
  systemctl disable --quiet --now evcore-postgresql.service
fi

start_services

cat <<TEXT
EVCore runs. Its settings are in ${settings}.
Create a station and a token, and it can charge at
ws://<this host>:9000/<station id>, the default address. See
https://github.com/evcorehq/evcore#first-charge
TEXT
