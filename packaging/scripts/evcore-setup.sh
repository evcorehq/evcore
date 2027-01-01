#!/bin/sh
# evcore-setup makes EVCore ready for stations. It starts a PostgreSQL and a
# queue for EVCore only, creates the database, prepares Zitadel when the
# package evcore-zitadel is there, then starts the services. The install of the
# package runs it. Run it again after you change a database, the queue,
# EVCORE_PUBLIC_URL or EVCORE_OIDC_ISSUER in /etc/evcore/evcore.env: it keeps
# what exists.
#
#   evcore-setup                      prepare and start everything
#   evcore-setup database             prepare and start only the database
#   evcore-setup new-admin-password   give the user admin a new password
#   evcore-setup station-certificates HOST
#                                     give the stations certificates, and let
#                                     them connect to wss://HOST:9443
set -eu

settings=/etc/evcore/evcore.env
template=/usr/share/evcore/evcore.env
postgresql=/usr/lib/evcore/postgresql
data=/var/opt/evcore/postgresql
socket=/run/evcore-postgresql
# The package evcore-zitadel has this program.
zitadel_setup=/usr/lib/evcore/zitadel-setup
# What the CSMS gets from it.
sign_in=/etc/evcore/sign-in.env
certificates=/etc/evcore/certificates
station_tls=/etc/evcore/station-tls.env
csms_settings=/etc/systemd/system/evcore-csms.service.d/station-authority.conf

fail() {
  echo "evcore-setup: $*" >&2
  exit 1
}

as_postgres() { runuser -u evcore-postgres -- "$@"; }

# query runs one SQL statement as the administrator of PostgreSQL.
query() {
  as_postgres "${postgresql}" psql -h "${socket}" -d postgres \
    -XtAq -v ON_ERROR_STOP=1 -c "$1"
}

# start_postgresql starts the PostgreSQL of EVCore and creates what is
# missing. The folder has the major version in its name, because each one has
# its own data format.
start_postgresql() {
  mkdir -p "${data%/*}"
  install -d -m 0700 -o evcore-postgres -g evcore-postgres "${data}"
  # The SELinux module of the package has the label of this folder. A PostgreSQL
  # that runs has the labels already, and removes files while restorecon reads
  # them, which makes restorecon fail.
  if command -v restorecon >/dev/null \
    && ! systemctl is-active --quiet evcore-postgresql.service; then
    restorecon -R "${data}"
  fi

  version="$("${postgresql}" version)" || fail "install PostgreSQL 16 or later"

  if ! as_postgres test -s "${data}/${version}/PG_VERSION"; then
    # A new database next to an old one would look like lost data.
    for old in "${data}"/*/PG_VERSION; do
      if [ -e "${old}" ]; then
        fail "the data in ${old%/*} needs the PostgreSQL of that version." \
          "Install it, or move the data as" \
          "https://github.com/evcorehq/evcore#upgrade-postgresql says"
      fi
    done

    # The sort order does not depend on the C library of the host, so an
    # upgrade of the host cannot damage an index. PostgreSQL 17 brought the
    # built-in one, which also knows the letters outside ASCII.
    if [ "${version}" -ge 17 ]; then
      set -- --locale-provider=builtin --builtin-locale=C.UTF-8
    else
      set --
    fi
    as_postgres "${postgresql}" initdb -D "${data}/${version}" --auth=peer \
      --encoding=UTF8 --locale=C "$@" >/dev/null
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

# prepare_certificates makes the certificate authority of the stations and the
# certificates of the gateway, unless the operator put their own in the folder.
prepare_certificates() {
  install -d -m 0750 -o root -g evcore "${certificates}"

  if [ ! -e "${certificates}/authority.crt" ]; then
    /usr/lib/evcore/csms authority create "${certificates}" "$1"
  fi

  for file in gateway.crt gateway.key; do
    [ -e "${certificates}/${file}" ] || fail \
      "with an authority of your own, put gateway.crt and gateway.key in ${certificates} too"
  done
  chown root:evcore "${certificates}/gateway.key"
  chmod 0640 "${certificates}/gateway.key"

  if [ ! -e "${station_tls}" ]; then
    cat >"${station_tls}" <<TEXT
# The gateway for stations with security profile 2 or 3. After a change, run:
#   sudo systemctl restart evcore-ocpp-gateway-tls
OCPP_STATION_LISTEN_ADDRESS=":9443"
OCPP_TLS_CERT_FILE="${certificates}/gateway.crt"
OCPP_TLS_KEY_FILE="${certificates}/gateway.key"
# The authorities that sign the certificates of the stations.
OCPP_STATION_CA_FILE="${certificates}/authority.crt"
# Each gateway on a queue needs a name of its own.
OCPP_GATEWAY_ID="$(uname -n)-tls"
TEXT
  fi

  # Without the key, another program signs the certificates. The CSMS and the
  # gateways run as one user, so a group that only the CSMS gets keeps the key
  # from the gateways, which face the network.
  if [ -e "${certificates}/authority.key" ]; then
    getent group evcore-authority >/dev/null || groupadd --system evcore-authority
    chown root:evcore-authority "${certificates}/authority.key"
    chmod 0640 "${certificates}/authority.key"
    mkdir -p "${csms_settings%/*}"
    cat >"${csms_settings}" <<TEXT
# Made by "evcore-setup station-certificates".
[Service]
SupplementaryGroups=evcore-authority
Environment=EVCORE_STATION_CA_CERT_FILE=${certificates}/authority.crt
Environment=EVCORE_STATION_CA_KEY_FILE=${certificates}/authority.key
TEXT
  fi

  systemctl daemon-reload
  systemctl enable --quiet evcore-ocpp-gateway-tls.service
  systemctl restart evcore-ocpp-gateway-tls.service
  systemctl try-restart evcore-csms.service
  sleep 1

  for service in evcore-ocpp-gateway-tls evcore-csms; do
    if systemctl is-enabled --quiet "${service}.service"; then
      systemctl is-active --quiet "${service}.service" || fail \
        "${service} does not run. See: journalctl -u ${service}"
    fi
  done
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
    if [ -e "${station_tls}" ]; then
      systemctl enable --quiet evcore-ocpp-gateway-tls.service
    fi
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

  for service in evcore-ocpp-gateway evcore-ocpp-gateway-tls \
    evcore-csms; do
    if systemctl is-enabled --quiet "${service}.service"; then
      systemctl is-active --quiet "${service}.service" || fail \
        "${service} does not run. See: journalctl -u ${service}"
    fi
  done
}

say_password() {
  cat <<TEXT

Sign in at $(setting EVCORE_PUBLIC_URL) as the user admin, with the password
  ${first_password}
Zitadel then asks for a new one. This password is not shown again.
TEXT
}

command="${1:-prepare}"
case "${command}" in
  prepare | database | new-admin-password) ;;
  station-certificates)
    [ "$#" -eq 2 ] || fail "usage: evcore-setup station-certificates HOST"
    ;;
  *) fail "usage: evcore-setup [database | new-admin-password | station-certificates HOST]" ;;
esac

[ "$(id -u)" -eq 0 ] || fail "run it as root: sudo evcore-setup"

# The user of PostgreSQL cannot read every folder that root can.
cd /

if [ ! -d /run/systemd/system ]; then
  fail "systemd does not run here, so start the programs in /usr/lib/evcore yourself"
fi

if [ "${command}" = station-certificates ]; then
  prepare_certificates "$2"
  cat <<TEXT
Stations with security profile 2 or 3 can connect to wss://$2:9443/<station id>.
Put the certificate of the authority in each station first:
  ${certificates}/authority.crt
TEXT
  exit 0
fi

systemctl daemon-reload

# Zitadel signs the users in when it is there, and the settings name no other
# provider. During an install of both packages, its files come before its user.
zitadel=
if [ -x "${zitadel_setup}" ] && [ -z "$(setting EVCORE_OIDC_ISSUER)" ] \
  && [ -z "${EVCORE_WITHOUT_ZITADEL:-}" ]; then
  zitadel=yes
fi

if [ "${command}" = new-admin-password ]; then
  [ -n "${zitadel}" ] || fail \
    "Zitadel does not sign the users in, so set the password at your provider"
  first_password="$("${zitadel_setup}" new-admin-password)"
  say_password
  exit 0
fi

# A database URL that somebody changed points to a database of their own.
zitadel_database=
if [ -n "${zitadel}" ] && "${zitadel_setup}" uses-evcore-database; then
  zitadel_database=yes
fi
if [ -n "${zitadel_database}" ] \
  || grep -qxF "$(grep '^OCPP_DATABASE_URL=' "${template}")" "${settings}"; then
  start_postgresql
  if [ -n "${zitadel_database}" ]; then
    "${zitadel_setup}" database
  fi
else
  systemctl disable --quiet --now evcore-postgresql.service
fi

if [ "${command}" = database ]; then
  exit 0
fi

# A queue URL without the socket of EVCore names a server of their own.
case "$(setting OCPP_QUEUE_URL)" in
  *unix:///run/evcore-queue/queue.sock*)
    systemctl enable --quiet evcore-queue.service
    systemctl start evcore-queue.service || fail \
      "the queue does not start. See: journalctl -u evcore-queue"
    ;;
  *) systemctl disable --quiet --now evcore-queue.service ;;
esac

# Charging does not need the sign-in, so a failure of Zitadel does not stop the
# rest.
first_password=
zitadel_fails=
if [ -n "${zitadel}" ]; then
  first_password="$("${zitadel_setup}" start)" || zitadel_fails=yes
else
  rm -f "${sign_in}"
  if [ -x "${zitadel_setup}" ]; then
    systemctl disable --quiet --now evcore-zitadel.service
  fi
fi

start_services
# The start of all services restarted Zitadel too.
if [ -n "${zitadel}" ] && [ -z "${zitadel_fails}" ]; then
  "${zitadel_setup}" wait || zitadel_fails=yes
fi
if [ -n "${zitadel_fails}" ]; then
  fail "EVCore runs, but nobody can sign in. After a repair, run evcore-setup"
fi
cat <<TEXT
EVCore runs. Its settings are in ${settings}.
Create a station and a token, and it can charge at
ws://<this host>:9000/<station id>, the default address. See
https://github.com/evcorehq/evcore#first-charge
TEXT

if [ -n "${first_password}" ]; then
  say_password
elif [ ! -x "${zitadel_setup}" ] && [ -z "$(setting EVCORE_OIDC_ISSUER)" ]; then
  cat <<TEXT

Nobody can sign in yet. Install the package evcore-zitadel, or set
EVCORE_OIDC_ISSUER in ${settings} for a provider of your own. See
https://github.com/evcorehq/evcore#sign-in
TEXT
fi
