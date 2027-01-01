#!/usr/bin/env bash
# Installs, upgrades and removes the package on this host, and charges with a
# simulated station. test-package.sh runs it in a container: it deletes the
# settings of EVCore, so never run it on a host you need.
#
# usage: check-install.sh <package file> <tools folder>
#
# The tools folder holds octane, engine-adapter, test-operator, test-sign-in,
# octane.yml and the stories.
set -euo pipefail

package="$1"
tools="$2"
settings=/etc/evcore/evcore.env
postgresql=/usr/lib/evcore/postgresql

# apt and dnf install the packages that evcore depends on.
case "${package}" in
  *.deb)
    export DEBIAN_FRONTEND=noninteractive
    install_package() { apt-get install -y "${package}"; }
    upgrade_package() { apt-get install -y --reinstall "${package}"; }
    remove_package() { dpkg -r evcore; }
    ;;
  *.rpm)
    install_package() { dnf install -y "${package}"; }
    upgrade_package() { dnf reinstall -y "${package}"; }
    remove_package() { rpm -e evcore; }
    ;;
  *)
    echo "unknown package: ${package}" >&2
    exit 2
    ;;
esac

step() { echo "--- $*"; }

fail() {
  echo "FAILED: $*" >&2
  journalctl --no-pager -n 40 -u evcore-ocpp -u evcore-ocpp-gateway \
    -u evcore-csms -u evcore-keycloak -u evcore-postgresql \
    -u evcore-queue >&2 || true
  exit 1
}

equal() { [[ "$2" == "$3" ]] || fail "$1: got '$2', want '$3'"; }

token() { sed -n 's/^OCPP_API_TOKEN="\(.*\)"$/\1/p' "${settings}"; }

api() {
  curl --silent --output /dev/null --write-out '%{http_code}' \
    -H "Authorization: Bearer $(token)" "$@"
}

gateway=http://localhost:9000

# station prints the HTTP status of a WebSocket handshake at the gateway, with
# the id of the station and more options for curl. curl keeps the
# open socket until --max-time, so its own exit code says nothing.
station() {
  curl --silent --output /dev/null --write-out '%{http_code}' --max-time 3 \
    --http1.1 -H 'Connection: Upgrade' -H 'Upgrade: websocket' \
    -H 'Sec-WebSocket-Version: 13' \
    -H 'Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==' \
    -H 'Sec-WebSocket-Protocol: ocpp1.6' \
    "${@:2}" "${gateway}/$1" || true
}

services_run() {
  for service in evcore-postgresql evcore-queue evcore-ocpp \
    evcore-ocpp-gateway evcore-keycloak evcore-csms; do
    systemctl is-active --quiet "${service}.service" \
      || fail "${service} does not run"
  done
}

# first_password prints the password in the output of evcore-setup. apt gives
# the scripts a terminal, which adds a carriage return to each line.
first_password() { tr -d '\r' <"$1" | sed -n '/as the user admin/{n;s/^ *//p}'; }

all_permissions='"stations.read","stations.write","stations.secure"'
all_permissions+=',"stations.command","charging.control","sites.read","sites.write"'
all_permissions+=',"tokens.read","tokens.write","sessions.read","audit.read"'
all_permissions+=',"users.read","users.write","roles.write"'

# knows prints what the web site knows about a user with one role: the name, the
# permissions, the page of Keycloak, and the site of the role.
knows() {
  local everywhere=true
  [[ -z "${4:-}" ]] || everywhere=false
  printf '{"name":"%s","grants":[{"permissions":[%s],"sites":[%s],"everySite":%s}],' \
    "$1" "$2" "${4:-}" "${everywhere}"
  printf '"managesUsers":true,"console":"%s"}' "${3:-}"
}

# signs_in signs the user admin in, and compares what the web site knows.
signs_in() {
  equal "$1" "$("${tools}/test-sign-in" -password "$2" -new-password "${3:-}" 2>&1)" \
    "$(knows admin "${all_permissions}" /auth/admin/evcore/console/)"
}

main_pid() { systemctl show --property MainPID --value "$1.service"; }

# queue_ping prints the answer of the queue to a system user, or nothing.
queue_ping() {
  runuser -u "$1" -- valkey-cli \
    -s /run/evcore-queue/queue.sock ping 2>/dev/null || true
}

# answers waits until an address answers with a status, for 30 seconds.
answers() {
  local status=""
  for _ in $(seq 30); do
    status="$(curl --silent --output /dev/null --write-out '%{http_code}' "$2" \
      || true)"
    [[ "${status}" == "$1" ]] && return
    sleep 1
  done
  fail "$2: got '${status}', want '$1'"
}

# charge runs the stories that end with a finished transaction, in OCPP 1.6
# and OCPP 2.0.1. The adapter does the steps of the operator: it creates the
# station and the token.
charge() {
  "${tools}/test-operator" -listen 127.0.0.1:8101 >/tmp/operator.log 2>&1 &
  local operator=$!
  ENGINE_API_ADDRESS=127.0.0.1:8080 ENGINE_API_TOKEN="$(token)" \
    REFERENCE_CSMS_URL=http://127.0.0.1:8101 \
    CONTROL_LISTEN_ADDRESS=127.0.0.1:8100 "${tools}/engine-adapter" \
    >/tmp/adapter.log 2>&1 &
  local adapter=$! status=0
  sleep 1
  (cd "${tools}" && ./octane --config octane.yml --no-cache run stories/*/ \
    --csms-endpoint ws://127.0.0.1:9000 \
    --control-endpoint http://127.0.0.1:8100 --report-dir /tmp/reports) \
    || status=$?
  kill "${adapter}" "${operator}"
  [[ "${status}" -eq 0 ]] || { cat /tmp/adapter.log /tmp/operator.log >&2; fail "a charge"; }
}

step "install on a host without PostgreSQL"
command -v postgres psql && fail "this host has a PostgreSQL already"
install_package | tee /tmp/install.log
version="$("${postgresql}" version)"
services_run
equal "mode of the settings" "$(stat -c '%a %U %G' "${settings}")" "640 root evcore"
equal "length of the token" "$(token | tr -d '\n' | wc -c)" 64
equal "create a station" \
  "$(api -X POST localhost:8080/v1/stations -d '{"stationId":"CP001"}')" 200
equal "a request without the token" \
  "$(curl -s -o /dev/null -w '%{http_code}' localhost:8080/v1/stations/CP001)" 401
equal "a known station" "$(station CP001)" 101
equal "an unknown station" "$(station NOPE)" 404

# Only the gateway answers other hosts.
address="$(hostname -I | awk '{print $1}')"
for port in 8080 8081 8082 8083; do
  (exec 3<>"/dev/tcp/${address}/${port}") 2>/dev/null \
    && fail "port ${port} answers on ${address}, not only on this host"
done
(exec 3<>"/dev/tcp/${address}/9000") 2>/dev/null \
  || fail "the gateway does not answer on ${address}"
# The packages of PostgreSQL and Valkey can start servers of their own, so this
# looks at the processes of EVCore.
for service in evcore-postgresql evcore-queue; do
  grep -q "pid=$(main_pid "${service}")," \
    <<<"$(ss --listening --tcp --numeric --processes)" \
    && fail "${service} listens on a port, not only on its socket"
done
runuser -u nobody -- "${postgresql}" psql -h /run/evcore-postgresql -U evcore \
  -d evcore -c 'SELECT 1' >/dev/null 2>&1 \
  && fail "another system user can sign in to PostgreSQL"
equal "mode of the data" \
  "$(stat -c '%a %U' "/var/opt/evcore/postgresql/${version}")" "700 evcore-postgres"

equal "the queue for the user evcore" "$(queue_ping evcore)" PONG
equal "the queue for another system user" "$(queue_ping nobody)" ""
equal "mode of the queue data" \
  "$(stat -c '%a %U' /var/lib/evcore/queue)" "700 evcore"

for name in OCPP_API_TOKEN OCPP_DATABASE_URL; do
  grep -qz "^${name}=" "/proc/$(main_pid evcore-ocpp-gateway)/environ" \
    && fail "evcore-ocpp-gateway has ${name}"
done
for service in evcore-ocpp evcore-ocpp-gateway evcore-keycloak; do
  grep -qz '^EVCORE_OIDC_CLIENT_SECRET=.' "/proc/$(main_pid "${service}")/environ" \
    && fail "${service} has the secret of the CSMS"
done
runuser -u evcore -- "${postgresql}" psql -h /run/evcore-postgresql evcore \
  -c 'SELECT 1 FROM keycloak.credential' >/dev/null 2>&1 \
  && fail "the services can read the passwords of the users"

step "web site"
grep -q '<h1>EVCore</h1>' <<<"$(curl --silent localhost:8081)" \
  || fail "the first page does not load"
script="$(curl --silent localhost:8081 \
  | sed -n 's/.*href="\.\([^"]*\.js\)".*/\1/p' | head -n 1)"
equal "a script of the page" "$(curl --silent --output /dev/null \
  --write-out '%{http_code}' "localhost:8081${script:-/none}")" 200
for page in station sites tokens sessions audit users roles; do
  equal "the page /${page}" "$(curl --silent --output /dev/null \
    --write-out '%{http_code}' "localhost:8081/${page}")" 200
done

step "sign in"
grep -q null <<<"$("${tools}/test-sign-in" -password wrong)" \
  || fail "a wrong password signs in"
grep -q null <<<"$("${tools}/test-sign-in" \
  -password "$(first_password /tmp/install.log)")" \
  || fail "the first password still works without a new one"
signs_in "the first sign-in" "$(first_password /tmp/install.log)" Second-1234567
signs_in "the second sign-in" Second-1234567
equal "the realm of the administrator of Keycloak" \
  "$(curl --silent --output /dev/null --write-out '%{http_code}' \
    localhost:8081/auth/realms/master)" 404

step "a new password for the admin"
evcore-setup new-admin-password | tee /tmp/password.log
signs_in "the sign-in after it" "$(first_password /tmp/password.log)" Third-12345678

step "tokens"
evcore-csms token set -group FLEET -holder "Ana Silva" CARD-1
evcore-csms token set CARD-2
evcore-csms token remove CARD-2
equal "the tokens" "$(evcore-csms token list | tr -s ' ')" \
  "ID STATUS EXPIRES GROUP HOLDER
CARD-1 Accepted never FLEET Ana Silva"
evcore-csms >/dev/null 2>&1 && fail "evcore-csms without a command serves"

step "charge, also without Keycloak"
systemctl stop evcore-keycloak.service
charge
systemctl start evcore-keycloak.service

step "charging sessions"
# has_session looks for an ended session with this energy, in Wh.
has_session() {
  evcore-csms session list | awk -v protocol="$1" -v energy="$2" \
    '$2 == protocol && $6 != "-" && $7 == energy { found = 1 } END { exit !found }'
}
for session in "ocpp1.6 1000" "ocpp2.0.1 150"; do
  for _ in $(seq 10); do
    # shellcheck disable=SC2086 # the two arguments
    has_session ${session} && continue 2
    sleep 1
  done
  evcore-csms session list >&2
  fail "no session of ${session} Wh"
done
sessions="$(evcore-csms session list)"
systemctl restart evcore-csms.service
sleep 2
equal "the sessions after a restart" "$(evcore-csms session list)" "${sessions}"

step "API"
keycloak=localhost:8081/auth
site=localhost:8081/api/v1
answers 200 "${keycloak}/realms/evcore/.well-known/openid-configuration"

# access_token prints the token that Keycloak gives for a form.
access_token() {
  curl --silent "${keycloak}/realms/evcore/protocol/openid-connect/token" "$@" \
    | sed -n 's/.*"access_token":"\([^"]*\)".*/\1/p'
}

# as_admin calls the administration of the realm, as the user admin.
as_admin() {
  curl --silent --show-error --fail -H "Authorization: Bearer ${admin}" \
    -H 'Content-Type: application/json' "$@"
}

# csms prints the status and the body of a call as the program billing.
csms() {
  curl --silent --write-out '%{http_code}' \
    -H "Authorization: Bearer ${billing}" "$@"
}

admin="$(access_token -d grant_type=password -d client_id=admin-cli \
  -d username=admin -d password=Third-12345678)"
realm="${keycloak}/admin/realms/evcore"

# give_role gives the program with this service account a role of the realm.
give_role() {
  as_admin "${realm}/users/$1/role-mappings/realm" \
    -d "[$(as_admin "${realm}/roles/$2")]"
}

# new_client adds a program, with a role if there is one, and sets account to
# its service account.
new_client() {
  local client
  client="$(as_admin -D - -o /dev/null "${realm}/clients" -d "{
    \"clientId\": \"$1\", \"secret\": \"$1-secret\", \"publicClient\": false,
    \"standardFlowEnabled\": false, \"serviceAccountsEnabled\": true}" \
    | sed -n 's|^[Ll]ocation: .*/clients/\([^[:space:]]*\).*|\1|p')"
  account="$(as_admin "${realm}/clients/${client}/service-account-user" \
    | sed 's/^{"id":"\([^"]*\)".*/\1/')"
  [[ -z "${2:-}" ]] || give_role "${account}" "$2"
}

program_token() {
  access_token -d grant_type=client_credentials -u "$1:$1-secret"
}

new_client billing
billing="$(program_token billing)"
equal "a program without a role" \
  "$(csms -o /dev/null "${site}/tokens")" 401
give_role "${account}" viewer
billing="$(program_token billing)"
grep -q '"holder":"Ana Silva".*200$' <<<"$(csms "${site}/tokens" | tr -d '\n')" \
  || fail "a viewer cannot read the tokens"
equal "a viewer changes nothing" \
  "$(csms -o /dev/null -X PUT "${site}/tokens/CARD-9" -d '{}')" 403
give_role "${account}" operator
billing="$(program_token billing)"
equal "nobody" \
  "$(curl --silent -o /dev/null -w '%{http_code}' "${site}/stations")" 401
equal "a token from the API" \
  "$(csms -o /dev/null -X PUT "${site}/tokens/CARD-9" -d '{"holder":"Ana"}')" 200
grep -q '^CARD-9 .*Ana' <<<"$(evcore-csms token list)" \
  || fail "the token of the API is not in the table"
equal "remove the token" "$(csms -X DELETE "${site}/tokens/CARD-9")" 204
equal "a site" "$(csms -o /dev/null "${site}/sites" -d '{"name": "Depot",
  "address": "Calle Mayor 1", "city": "Madrid", "country": "ESP",
  "latitude": 40.4, "longitude": -3.7, "timeZone": "Europe/Madrid"}')" 201
equal "a station from the API" "$(csms -o /dev/null "${site}/stations" \
  -d '{"stationId": "CP002", "securityProfile": 1}')" 201
equal "the site of the station" "$(csms -o /dev/null -X PUT \
  "${site}/stations/CP002/site" -d '{"siteId": 1}')" 200
grep -q '"siteId":1' <<<"$(csms "${site}/stations/CP002")" \
  || fail "the station is not in its site"
equal "remove the station" "$(csms -X DELETE "${site}/stations/CP002")" 204
grep -q '"energyWh":150,' <<<"$(csms "${site}/sessions")" \
  || fail "the API does not list the sessions"
grep -q '"name":"service-account-billing"},"operation":"deleteStation","target":"/stations/CP002"' \
  <<<"$(csms "${site}/audit")" || fail "the audit log misses a change"

step "users and roles"
equal "an operator does not see the users" \
  "$(csms -o /dev/null "${site}/users")" 403
give_role "${account}" admin
billing="$(program_token billing)"
equal "a role" "$(csms -o /dev/null -X PUT "${site}/roles/night-shift" \
  -d '{"description": "Night", "everySite": true,
    "permissions": ["charging.control"]}')" 200
created="$(csms "${site}/users" -d '{"name": "eva", "enabled": true,
  "email": "eva@example.org", "roles": ["night-shift"]}')"
field() { sed -n "s/.*\"$1\":\"\([^\"]*\)\".*/\1/p" <<<"${created}"; }
eva="$(field id)"
eva_signs_in() { "${tools}/test-sign-in" -user eva "$@" 2>&1; }
equal "the first sign-in of a user" "$(eva_signs_in \
  -password "$(field password)" -new-password Eva-123456789)" \
  "$(knows eva '"stations.read","charging.control"')"
equal "another role" "$(csms -o /dev/null -X PUT "${site}/users/${eva}" \
  -d '{"enabled": true, "email": "eva@example.org", "roles": ["viewer"]}')" 200
equal "the sign-in with another role" \
  "$(eva_signs_in -password Eva-123456789)" "$(knows eva \
    '"stations.read","sites.read","tokens.read","sessions.read","audit.read"')"
# A program that is an admin is no administrator of Keycloak.
boss="$(as_admin "${realm}/users?username=admin&exact=true" \
  | sed 's/^\[{"id":"\([^"]*\)".*/\1/')"
equal "a new password for an administrator of Keycloak" \
  "$(csms -o /dev/null -X POST "${site}/users/${boss}/password")" 409
grep -q '"name":"eva".*200$' <<<"$(csms "${site}/users?search=eva" \
  | tr -d '\n')" || fail "the search does not find a user"
equal "disable a user" "$(csms -o /dev/null -X PUT "${site}/users/${eva}" \
  -d '{"enabled": false, "roles": ["viewer"]}')" 200
equal "the sign-in of a disabled user" \
  "$(eva_signs_in -password Eva-123456789)" null
equal "a role for one site" "$(csms -o /dev/null -X PUT "${site}/roles/depot" \
  -d '{"description": "", "everySite": false, "sites": [1],
    "permissions": ["stations.read"]}')" 200
equal "a user with this role" "$(csms -o /dev/null -X PUT \
  "${site}/users/${eva}" -d '{"enabled": true, "roles": ["depot"]}')" 200
equal "the sign-in with this role" "$(eva_signs_in -password Eva-123456789)" \
  "$(knows eva '"stations.read"' "" 1)"
equal "a station at the site" "$(csms -o /dev/null "${site}/stations" \
  -d '{"stationId": "CP004", "siteId": 1}')" 201
new_client depot depot
admin_token="${billing}"
billing="$(program_token depot)"
stations="$(csms "${site}/stations")"
if ! grep -q '"stationId":"CP004"' <<<"${stations}" \
  || grep -q '"stationId":"CP001"' <<<"${stations}"; then
  fail "a role for one site lists the wrong stations: ${stations}"
fi
equal "a station at another site" \
  "$(csms -o /dev/null "${site}/stations/CP001")" 404
billing="${admin_token}"
equal "remove the station at the site" \
  "$(csms -X DELETE "${site}/stations/CP004")" 204
equal "remove a role" "$(csms -X DELETE "${site}/roles/night-shift")" 204
equal "remove a user" "$(csms -X DELETE "${site}/users/${eva}")" 204
equal "a user that is gone" \
  "$(csms -o /dev/null "${site}/users/${eva}")" 404

step "station certificates"
certificates=/etc/evcore/certificates
gateway=https://localhost:9443
equal "TLS before the setup" "$(station CP001 --insecure)" 000
evcore-setup station-certificates localhost
evcore-setup station-certificates localhost
equal "mode of the key of the authority" \
  "$(stat -c '%a %U %G' "${certificates}/authority.key")" "640 root evcore-authority"
equal "mode of the key of the gateway" \
  "$(stat -c '%a %U %G' "${certificates}/gateway.key")" "640 root evcore"
runuser -u evcore -- cat "${certificates}/authority.key" >/dev/null 2>&1 \
  && fail "the gateway can read the key of the authority"
password="$(csms "${site}/stations" -d '{"stationId": "CP003",
  "securityProfile": 2, "certificateSubject": {"serialNumber": "S3",
  "organization": "Acme"}}' \
  | sed -n 's/.*"authorizationKey":"\([^"]*\)".*/\1/p')"
"${tools}/test-certificate" -password "${password}" -folder /tmp \
  -authority "${certificates}/authority.crt" \
  || fail "the station gets no certificate"
trusted=(--cacert "${certificates}/authority.crt")
grep -q '"securityProfile":3,.*200$' <<<"$(csms -X PUT \
  "${site}/stations/CP003/security" -d '{"securityProfile": 3}' \
  | tr -d '\n')" || fail "the station does not go to security profile 3"
# The CSMS writes that after the answer of the station.
for _ in $(seq 20); do
  known="$(csms "${site}/stations/CP003")"
  grep -q '"certificateExpiresAt":"20' <<<"${known}" && break
  sleep 0.5
done
grep -q '"certificateExpiresAt":"20' <<<"${known}" \
  || fail "the CSMS does not know when the certificate ends"
equal "a station with its certificate" "$(station CP003 "${trusted[@]}" \
  --cert /tmp/station.crt --key /tmp/station.key)" 101
equal "a station without its certificate" \
  "$(station CP003 "${trusted[@]}")" 401
gateway=http://localhost:9000
equal "a station without TLS" "$(station CP001)" 101

step "back up"
(cd / && runuser -u evcore-postgres -- "${postgresql}" pg_dump \
  -h /run/evcore-postgresql evcore) >/tmp/evcore.sql
for table in csms.token csms.session csms.audit keycloak.user_entity; do
  grep -q "^COPY ${table} " /tmp/evcore.sql || fail "the backup has no ${table}"
done

step "a disabled service stays disabled"
systemctl disable --quiet --now evcore-csms.service
evcore-setup
systemctl is-active --quiet evcore-csms.service && fail "the CSMS runs"
systemctl enable --quiet --now evcore-csms.service

step "a PostgreSQL without its data"
# Without the names of the services, this does not wait until they stopped.
systemctl stop evcore.target 'evcore-*'
mv "/var/opt/evcore/postgresql/${version}" /var/opt/evcore/old
timeout 30 systemctl start evcore-postgresql.service 2>/dev/null \
  && fail "PostgreSQL starts without its data"
[[ "$(systemctl show --property SubState --value evcore-postgresql.service)" \
  != start-post ]] || fail "the start waits for a PostgreSQL that stopped"
systemctl stop evcore-postgresql.service

step "move the data to a new database"
evcore-setup database
systemctl is-active --quiet evcore-ocpp.service \
  && fail "the core runs before its data is there"
as_postgres() {
  (cd / && runuser -u evcore-postgres -- "${postgresql}" "$@" \
    -h /run/evcore-postgresql)
}
for sql in 'DROP DATABASE evcore' 'CREATE DATABASE evcore OWNER evcore'; do
  as_postgres psql postgres -c "${sql}"
done
as_postgres psql -v ON_ERROR_STOP=1 evcore </tmp/evcore.sql >/dev/null
systemctl start evcore.target
services_run
answers 401 localhost:8080/v1/stations/CP001
grep -q '^CARD-1 ' <<<"$(evcore-csms token list)" || fail "the token is gone"
rm -r /var/opt/evcore/old

step "restart with the target"
core="$(main_pid evcore-ocpp)"
systemctl restart evcore.target
answers 401 localhost:8080/v1/stations/CP001
services_run
[[ "$(main_pid evcore-ocpp)" != "${core}" ]] \
  || fail "the target did not restart the core"

step "a PostgreSQL of your own"
own=/var/tmp/own
as_own() { runuser -u evcore-postgres -- "$@"; }
as_own "${postgresql}" initdb -D "${own}" --auth=trust --username=evcore >/dev/null
as_own "${postgresql}" pg_ctl -D "${own}" -l /var/tmp/own.log -w \
  -o "-c listen_addresses=127.0.0.1 -c port=5433 -k /var/tmp" start >/dev/null
"${postgresql}" psql -h 127.0.0.1 -p 5433 -U evcore postgres \
  -c 'CREATE SCHEMA keycloak' >/dev/null
cp -p "${settings}" /root/evcore.env
sed -i 's|^OCPP_DATABASE_URL=.*|OCPP_DATABASE_URL="postgres://evcore@127.0.0.1:5433/postgres?sslmode=disable"|' \
  "${settings}"
cat >>"${settings}" <<'TEXT'
KC_DB_URL="jdbc:postgresql://127.0.0.1:5433/postgres"
KC_DB_USERNAME="evcore"
TEXT
evcore-setup | tee /tmp/own.log
signs_in "the sign-in on the other database" "$(first_password /tmp/own.log)" \
  Fourth-1234567
systemctl is-active --quiet evcore-postgresql.service \
  && fail "the PostgreSQL of the package runs"
equal "the tokens in the other database" "$(evcore-csms token list | wc -l)" 1
cp -p /root/evcore.env "${settings}"
evcore-setup
services_run
as_own "${postgresql}" pg_ctl -D "${own}" -m immediate stop >/dev/null
signs_in "the sign-in on the first database again" Third-12345678

step "a queue of your own"
runuser -u evcore -- valkey-server --port 6380 \
  --bind 127.0.0.1 --dir /var/tmp --appendonly no --save '' --daemonize yes \
  >/dev/null
sed -i 's|^OCPP_QUEUE_URL=.*|OCPP_QUEUE_URL="redis://127.0.0.1:6380/0"|' \
  "${settings}"
evcore-setup
systemctl is-active --quiet evcore-queue.service \
  && fail "the queue of the package runs"
equal "a station on the other queue" "$(station CP001)" 101
cp -p /root/evcore.env "${settings}"
evcore-setup
services_run
valkey-cli -p 6380 shutdown nosave || true
equal "a station on the first queue again" "$(station CP001)" 101

step "a provider of your own"
echo 'EVCORE_OIDC_ISSUER="https://provider.example"' >>"${settings}"
evcore-setup
systemctl is-active --quiet evcore-keycloak.service \
  && fail "the Keycloak of the package runs"
equal "Keycloak through the CSMS" \
  "$(curl --silent --output /dev/null --write-out '%{http_code}' \
    localhost:8081/auth/realms/evcore/account)" 404
cp -p /root/evcore.env "${settings}"
evcore-setup
services_run

step "upgrade"
before="$(token)"
core="$(main_pid evcore-ocpp)"
upgrade_package
services_run
answers 401 localhost:8080/v1/stations/CP001
equal "the token after an upgrade" "$(token)" "${before}"
[[ "$(main_pid evcore-ocpp)" != "${core}" ]] \
  || fail "the upgrade did not restart the core"

if [[ "${package}" == *.deb ]]; then
  step "a security fix of PostgreSQL and Valkey"
  database="$(main_pid evcore-postgresql)"
  queue="$(main_pid evcore-queue)"
  apt-get install -y --reinstall "postgresql-${version}" valkey-server
  [[ "$(main_pid evcore-postgresql)" != "${database}" ]] \
    || fail "the old PostgreSQL still runs"
  [[ "$(main_pid evcore-queue)" != "${queue}" ]] \
    || fail "the old Valkey still runs"
  # The core stops when the queue is away for too long. systemd starts it again.
  answers 401 localhost:8080/v1/stations/CP001
  services_run
fi

step "start with the host"
for unit in evcore.target evcore-ocpp.service evcore-ocpp-gateway.service \
  evcore-csms.service evcore-postgresql.service evcore-queue.service \
  evcore-keycloak.service; do
  systemctl is-enabled --quiet "${unit}" \
    || fail "${unit} does not start with the host"
done

step "remove"
remove_package
for service in evcore-postgresql evcore-queue evcore-ocpp evcore-ocpp-gateway \
  evcore-ocpp-gateway-tls evcore-keycloak evcore-csms; do
  systemctl is-active --quiet "${service}.service" && fail "${service} runs"
done
equal "the token after a removal" "$(token)" "${before}"

step "install again: the station and the token are still there"
install_package
services_run
equal "the station after a new install" \
  "$(api localhost:8080/v1/stations/CP001)" 200
grep -q '^CARD-1 ' <<<"$(evcore-csms token list)" || fail "the token is gone"
gateway=https://localhost:9443
equal "a station with its certificate" "$(station CP003 "${trusted[@]}" \
  --cert /tmp/station.crt --key /tmp/station.key)" 101
gateway=http://localhost:9000

if [[ "${package}" == *.deb ]]; then
  step "purge"
  dpkg --purge evcore
  [[ ! -e /etc/evcore ]] || fail "the purge left /etc/evcore"
  [[ -s /var/opt/evcore/postgresql/${version}/PG_VERSION ]] \
    || fail "the purge deleted the database"

  step "install after a purge: the users are still there"
  install_package
  services_run
  signs_in "the sign-in with a new secret" Third-12345678
fi

echo "passed: ${package}"
