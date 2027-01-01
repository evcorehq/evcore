#!/bin/sh
# evcore-setup makes EVCore ready for stations. It starts a PostgreSQL and a
# queue for EVCore only, creates the database and the users of Keycloak,
# then starts the services. The install of the package runs it. Run it again
# after you change a database, the queue or EVCORE_OIDC_ISSUER in
# /etc/evcore/evcore.env: it keeps what exists.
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
keycloak_data=/var/lib/evcore/keycloak
certificates=/etc/evcore/certificates
station_tls=/etc/evcore/station-tls.env
csms_settings=/etc/systemd/system/evcore-csms.service.d/station-authority.conf
# The first password of the user admin, when this run creates it.
first_password=

fail() {
  echo "evcore-setup: $*" >&2
  exit 1
}

as_postgres() { runuser -u evcore-postgres -- "$@"; }

# query runs one SQL statement as the administrator of PostgreSQL, in the
# database postgres or the one in the second argument.
query() {
  as_postgres "${postgresql}" psql -h "${socket}" -d "${2:-postgres}" \
    -XtAq -v ON_ERROR_STOP=1 -c "$1"
}

# label gives a folder of EVCore an SELinux label of the distribution. Red Hat
# limits PostgreSQL and Valkey to the folders with their labels. Hosts without
# SELinux do not have these programs.
label() {
  if ! command -v semanage >/dev/null || ! selinuxenabled; then
    return
  fi

  # SELinux knows /run by its old name.
  case "$1" in
    /run/*) files="/var$1(/.*)?" ;;
    *) files="$1(/.*)?" ;;
  esac

  if ! grep -qsF "${files} " /etc/selinux/*/contexts/files/file_contexts.local; then
    semanage fcontext --add --type "$2" "${files}" \
      || fail "SELinux does not accept the label of $1"
  fi

  if [ -e "$1" ]; then
    restorecon -R "$1"
  fi
}

# start_postgresql starts the PostgreSQL of EVCore and creates what is
# missing. The folder has the major version in its name, because each one has
# its own data format.
start_postgresql() {
  mkdir -p "${data%/*}"
  install -d -m 0700 -o evcore-postgres -g evcore-postgres "${data}"
  label "${data}" postgresql_db_t
  label "${socket}" postgresql_var_run_t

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

  for role in evcore evcore-keycloak; do
    if [ -z "$(query "SELECT 1 FROM pg_roles WHERE rolname = '${role}'")" ]; then
      query "CREATE ROLE \"${role}\" LOGIN"
    fi
  done

  if [ -z "$(query "SELECT 1 FROM pg_database WHERE datname = 'evcore'")" ]; then
    query 'CREATE DATABASE evcore OWNER evcore'
  fi

  # Only Keycloak reads its schema, because it holds the password hashes.
  query 'SET client_min_messages = warning;
    CREATE SCHEMA IF NOT EXISTS keycloak AUTHORIZATION "evcore-keycloak"' evcore
}

# setting prints the value of one line of the settings file, without quotes.
setting() {
  sed -n "s/^$1=\"\{0,1\}\([^\"]*\)\"\{0,1\}\$/\1/p" "${settings}" | tail -n 1
}

random() { od -An -N"$1" -tx1 /dev/urandom | tr -d ' \n'; }

# create_realm gives Keycloak the realm evcore, with its roles, the CSMS and
# the user admin. Keycloak skips a realm that exists. That takes half a
# minute, so it runs once for each database.
create_realm() {
  done_for="$(printf 'realm in %s' "${KC_DB_URL}" | sha256sum)"

  if [ "$(cat /var/lib/evcore/realm 2>/dev/null)" = "${done_for}" ]; then
    return
  fi

  echo "Preparing Keycloak. This takes up to a minute."
  systemctl stop evcore-keycloak.service
  install -d -m 0700 -o evcore-keycloak -g evcore-keycloak "${keycloak_data}"

  EVCORE_OIDC_CLIENT_SECRET="$(setting EVCORE_OIDC_CLIENT_SECRET)"
  EVCORE_ADMIN_PASSWORD="$(random 10)"
  # Keycloak offers a page to create the administrator of all realms until
  # there is one. So there is one, with a password that nobody knows.
  KC_BOOTSTRAP_ADMIN_USERNAME=bootstrap
  KC_BOOTSTRAP_ADMIN_PASSWORD="$(random 32)"
  export EVCORE_OIDC_CLIENT_SECRET EVCORE_ADMIN_PASSWORD \
    KC_BOOTSTRAP_ADMIN_USERNAME KC_BOOTSTRAP_ADMIN_PASSWORD

  output="$(runuser -u evcore-keycloak -- /usr/lib/evcore/keycloak import \
    --optimized --override=false --file=/usr/share/evcore/realm.json 2>&1)" \
    || fail "Keycloak cannot create its realm:
${output}"
  unset KC_BOOTSTRAP_ADMIN_USERNAME KC_BOOTSTRAP_ADMIN_PASSWORD

  case "${output}" in
    *"Realm 'evcore' imported"*) first_password="${EVCORE_ADMIN_PASSWORD}" ;;
    # The realm of an earlier install knows an earlier secret.
    *) as_administrator set_client_secret ;;
  esac

  echo "${done_for}" >/var/lib/evcore/realm
}

kcadm() {
  runuser -u evcore-keycloak -- env JAVA_HOME=/opt/evcore/embedded/java \
    /opt/evcore/embedded/keycloak/bin/kcadm.sh "$@" \
    --config "${keycloak_data}/kcadm.config"
}

# as_administrator runs a function while there is an administrator of all
# realms that kcadm uses. Only a stopped Keycloak can create one.
as_administrator() {
  administrator="setup-$(random 8)"
  KC_CLI_PASSWORD="$(random 32)"
  export KC_CLI_PASSWORD

  systemctl stop evcore-keycloak.service
  runuser -u evcore-keycloak -- /usr/lib/evcore/keycloak bootstrap-admin user \
    --optimized --no-prompt --username "${administrator}" \
    --password:env KC_CLI_PASSWORD >/dev/null
  systemctl start evcore-keycloak.service

  kcadm config credentials --server http://127.0.0.1:8083/auth \
    --realm master --user "${administrator}" 2>/dev/null
  "$@"
  kcadm delete "users/$(kcadm get users -r master \
    -q "username=${administrator}" --fields id --format csv --noquotes)" \
    -r master
  rm -f "${keycloak_data}/kcadm.config"
}

set_client_secret() {
  client="$(kcadm get clients -r evcore -q clientId=csms --fields id \
    --format csv --noquotes)"
  # The secret goes through a pipe, because other users see the arguments.
  printf '{"secret": "%s"}' "$(setting EVCORE_OIDC_CLIENT_SECRET)" \
    | kcadm update "clients/${client}" -r evcore --merge -f -
}

set_admin_password() {
  first_password="$(random 10)"
  user="$(kcadm get users -r evcore -q username=admin -q exact=true \
    --fields id --format csv --noquotes)"
  [ -n "${user}" ] || fail "Keycloak has no user admin"
  printf '{"type": "password", "value": "%s", "temporary": true}' \
    "${first_password}" \
    | kcadm update "users/${user}/reset-password" -r evcore -n -f -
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

  for service in evcore-ocpp-gateway evcore-ocpp-gateway-tls evcore-keycloak \
    evcore-csms; do
    if systemctl is-enabled --quiet "${service}.service"; then
      systemctl is-active --quiet "${service}.service" || fail \
        "${service} does not run. See: journalctl -u ${service}"
    fi
  done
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

# Another provider signs the users in when the settings name one.
keycloak=yes
if [ -n "$(setting EVCORE_OIDC_ISSUER)" ]; then
  keycloak=
fi

# A database URL that somebody changed points to a database of their own.
if grep -qxF "$(grep '^OCPP_DATABASE_URL=' "${template}")" "${settings}" \
  || { [ -n "${keycloak}" ] && [ -z "$(setting KC_DB_URL)" ]; }; then
  start_postgresql
else
  systemctl disable --quiet --now evcore-postgresql.service
fi

if [ "${command}" = database ]; then
  exit 0
fi

# A queue URL without the socket of EVCore names a server of their own.
case "$(setting OCPP_QUEUE_URL)" in
  *unix:///run/evcore-queue/queue.sock*)
    label /var/lib/evcore/queue redis_var_lib_t
    label /run/evcore-queue redis_var_run_t
    systemctl enable --quiet evcore-queue.service
    systemctl start evcore-queue.service || fail \
      "the queue does not start. See: journalctl -u evcore-queue"
    ;;
  *) systemctl disable --quiet --now evcore-queue.service ;;
esac

KC_DB_URL="$(setting KC_DB_URL)"
KC_DB_USERNAME="$(setting KC_DB_USERNAME)"
KC_DB_PASSWORD="$(setting KC_DB_PASSWORD)"
export KC_DB_URL KC_DB_USERNAME KC_DB_PASSWORD

if [ -n "${keycloak}" ]; then
  create_realm
  systemctl enable --quiet evcore-keycloak.service
else
  systemctl disable --quiet --now evcore-keycloak.service
fi

if [ "${command}" = new-admin-password ]; then
  [ -n "${keycloak}" ] || fail "another provider signs the users in"
  as_administrator set_admin_password
else
  start_services
  cat <<TEXT
EVCore runs. Its settings are in ${settings}.
Create a station and a token, and it can charge at
ws://<this host>:9000/<station id>, the default address. See
https://github.com/evcorehq/evcore#first-charge
TEXT
fi

if [ -n "${first_password}" ]; then
  cat <<TEXT

Sign in at $(setting EVCORE_PUBLIC_URL) as the user admin, with the password
  ${first_password}
Keycloak then asks for a new one. This password is not shown again.
TEXT
fi
