#!/usr/bin/env bash
# Installs, upgrades and removes the package on this host, and charges with a
# simulated station. test-package.sh runs it in a container: it deletes the
# settings of EVCore, so never run it on a host you need.
#
# usage: check-install.sh <package file> <evcore-ocpp package file> <tools folder>
#
# The tools folder holds octane, engine-adapter, test-operator, test-provider,
# octane.yml and the stories.
set -euo pipefail

package="$1"
engine="$2"
tools="$3"
settings=/etc/evcore/evcore.env
postgresql=/usr/lib/evcore/postgresql

# apt and dnf install the packages that evcore depends on.
case "${package}" in
  *.deb)
    export DEBIAN_FRONTEND=noninteractive
    install_package() { apt-get install -y "${package}" "${engine}"; }
    upgrade_engine() { apt-get install -y --reinstall "${engine}"; }
    upgrade_package() { apt-get install -y --reinstall "${package}"; }
    remove_package() { dpkg -r evcore; }
    ;;
  *.rpm)
    install_package() { dnf install -y "${package}" "${engine}"; }
    upgrade_engine() {
      dnf reinstall -y "${engine}"
      # rpm has no trigger for it. README.md says this too.
      systemctl try-restart evcore-ocpp.service
    }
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
    -u evcore-csms -u evcore-postgresql -u ocpp >&2 || true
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
  for service in evcore-postgresql evcore-ocpp evcore-csms; do
    systemctl is-active --quiet "${service}.service" \
      || fail "${service} does not run"
  done
  for service in evcore-ocpp-gateway ocpp ocpp-gateway; do
    ! systemctl is-active --quiet "${service}.service" \
      || fail "${service} runs next to evcore-ocpp"
  done
}

all_permissions='"stations.read","stations.write","stations.secure"'
all_permissions+=',"stations.command","charging.control","sites.read","sites.write"'
all_permissions+=',"tokens.read","tokens.write","sessions.read","audit.read"'
all_permissions+=',"users.read","roles.write"'

provider=http://127.0.0.1:8090
users_page="${provider}/users"

# account prints a user or a program of the provider, with one role or none.
account() { printf '{"name":"%s","roles":[%s]}' "$1" "${2:+\"$2\"}"; }

# signs_in signs a user in, and prints what the web site knows about them:
# signs_in NAME [ROLE]. The provider asks for nothing.
signs_in() {
  curl --silent --fail -X PUT "${provider}/user" -d "$(account "$@")"
  rm -f /tmp/jar
  curl --silent --location --cookie /tmp/jar --cookie-jar /tmp/jar \
    --output /dev/null localhost:8081/auth/csms/sign-in
  curl --silent --cookie /tmp/jar localhost:8081/api/me
}

# knows prints what the web site knows about a user with one role: the name,
# the permissions, and the site of the role.
knows() {
  local everywhere=true
  [[ -z "${3:-}" ]] || everywhere=false
  printf '{"name":"%s","grants":[{"permissions":[%s],"sites":[%s],"everySite":%s}],' \
    "$1" "$2" "${3:-}" "${everywhere}"
  printf '"usersUrl":"%s"}' "${users_page}"
}

main_pid() { systemctl show --property MainPID --value "$1.service"; }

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
    TCSMS_URL=http://127.0.0.1:8101 \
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
answers 401 localhost:8080/v1/stations/CP001
equal "mode of the settings" "$(stat -c '%a %U %G' "${settings}")" "640 root evcore"
equal "length of the token" "$(token | tr -d '\n' | wc -c)" 64
equal "create a station" \
  "$(api -X POST localhost:8080/v1/stations -d '{"stationId":"CP001"}')" 200
equal "a request without the token" \
  "$(curl -s -o /dev/null -w '%{http_code}' localhost:8080/v1/stations/CP001)" 401
equal "a known station" "$(station CP001)" 101
equal "an unknown station" "$(station NOPE)" 404

# Only the port of the stations answers other hosts.
address="$(hostname -I | awk '{print $1}')"
for port in 8080 8081 8082; do
  (exec 3<>"/dev/tcp/${address}/${port}") 2>/dev/null \
    && fail "port ${port} answers on ${address}, not only on this host"
done
(exec 3<>"/dev/tcp/${address}/9000") 2>/dev/null \
  || fail "no port for the stations on ${address}"
# The package of PostgreSQL can start a server of its own, so this looks at the
# process of EVCore.
grep -q "pid=$(main_pid evcore-postgresql)," \
  <<<"$(ss --listening --tcp --numeric --processes)" \
  && fail "evcore-postgresql listens on a port, not only on its socket"
runuser -u nobody -- "${postgresql}" psql -h /run/evcore-postgresql -U evcore \
  -d evcore -c 'SELECT 1' >/dev/null 2>&1 \
  && fail "another system user can sign in to PostgreSQL"
equal "mode of the data" \
  "$(stat -c '%a %U' "/var/opt/evcore/postgresql/${version}")" "700 evcore-postgres"

output="$(ocpp-ctl reconfigure 2>&1)" && fail "ocpp-ctl starts a second engine"
[[ "${output}" == *"the package evcore runs the engine"* ]] \
  || fail "ocpp-ctl does not name evcore: ${output}"

step "web site"
grep -q '<h1>EVCore</h1>' <<<"$(curl --silent localhost:8081)" \
  || fail "the first page does not load"
script="$(curl --silent localhost:8081 \
  | sed -n 's/.*href="\.\([^"]*\.js\)".*/\1/p' | head -n 1)"
equal "a script of the page" "$(curl --silent --output /dev/null \
  --write-out '%{http_code}' "localhost:8081${script:-/none}")" 200
for page in station sites tokens sessions audit roles; do
  equal "the page /${page}" "$(curl --silent --output /dev/null \
    --write-out '%{http_code}' "localhost:8081/${page}")" 200
done

step "no provider for the sign-in yet"
grep -q evcore-zitadel <<<"$(tr -d '\r' </tmp/install.log)" \
  || fail "the install does not say how to sign in"
grep -q evcore-zitadel <<<"$(curl --silent localhost:8081/auth/csms/sign-in)" \
  || fail "the web site does not say how to sign in"
equal "the API" "$(curl --silent --output /dev/null --write-out '%{http_code}' \
  localhost:8081/api/v1/stations)" 401

step "tokens"
evcore-csms token set -group FLEET -holder "Ana Silva" CARD-1
evcore-csms token set CARD-2
evcore-csms token remove CARD-2
equal "the tokens" "$(evcore-csms token list | tr -s ' ')" \
  "ID STATUS EXPIRES GROUP HOLDER
CARD-1 Accepted never FLEET Ana Silva"
evcore-csms >/dev/null 2>&1 && fail "evcore-csms without a command serves"

step "charge, without a provider"
# The stories of OCPP 2.0.1 use no security profile, which the spec does not
# allow.
cp -p "${settings}" /root/secure.env
echo 'OCPP_ALLOW_SECURITY_PROFILE_0="true"' >>"${settings}"
evcore-setup
charge
cp -p /root/secure.env "${settings}"
evcore-setup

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

step "a provider of your own"
"${tools}/test-provider" >/tmp/provider.log 2>&1 &
cat >>"${settings}" <<TEXT
EVCORE_OIDC_ISSUER="${provider}"
EVCORE_OIDC_CLIENT_SECRET="secret"
EVCORE_OIDC_USERS_URL="${users_page}"
TEXT
evcore-setup
services_run
equal "an admin" "$(signs_in ana admin)" "$(knows ana "${all_permissions}")"
grep -qz '^EVCORE_OIDC_CLIENT_SECRET=.' \
  "/proc/$(main_pid evcore-ocpp)/environ" \
  && fail "the engine has the secret of the CSMS"

step "API"
site=localhost:8081/api/v1

# csms prints the status and the body of a call as the program billing.
csms() {
  curl --silent --write-out '%{http_code}' \
    -H "Authorization: Bearer ${billing}" "$@"
}

program_token() {
  curl --silent --fail "${provider}/token/program" -d "$(account "$@")"
}

billing="$(program_token billing)"
equal "a program without a role" \
  "$(csms -o /dev/null "${site}/tokens")" 403
billing="$(program_token billing viewer)"
grep -q '"holder":"Ana Silva".*200$' <<<"$(csms "${site}/tokens" | tr -d '\n')" \
  || fail "a viewer cannot read the tokens"
equal "a viewer changes nothing" \
  "$(csms -o /dev/null -X PUT "${site}/tokens/CARD-9" -d '{}')" 403
billing="$(program_token billing operator)"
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
grep -q '"name":"billing"},"operation":"deleteStation","target":"/stations/CP002"' \
  <<<"$(csms "${site}/audit")" || fail "the audit log misses a change"

step "roles"
equal "an operator does not change a role" "$(csms -o /dev/null -X PUT \
  "${site}/roles/night-shift" -d '{"description": "", "everySite": true,
    "permissions": ["charging.control"]}')" 403
billing="$(program_token billing admin)"
equal "a role" "$(csms -o /dev/null -X PUT "${site}/roles/night-shift" \
  -d '{"description": "Night", "everySite": true,
    "permissions": ["charging.control"]}')" 200
equal "a user with this role" "$(signs_in eva night-shift)" \
  "$(knows eva '"stations.read","charging.control"')"
equal "a role for one site" "$(csms -o /dev/null -X PUT "${site}/roles/depot" \
  -d '{"description": "", "everySite": false, "sites": [1],
    "permissions": ["stations.read"]}')" 200
equal "a user with a role for one site" "$(signs_in eva depot)" \
  "$(knows eva '"stations.read"' 1)"
equal "a user without a role" "$(signs_in eva | sed 's/.*"grants":\(\[[^]]*\]\).*/\1/')" "[]"
equal "a station at the site" "$(csms -o /dev/null "${site}/stations" \
  -d '{"stationId": "CP004", "siteId": 1}')" 201
admin_token="${billing}"
billing="$(program_token depot depot)"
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
  && fail "the engine can read the key of the authority"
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
for table in csms.token csms.session csms.audit; do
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
cp -p "${settings}" /root/evcore.env
sed -i 's|^OCPP_DATABASE_URL=.*|OCPP_DATABASE_URL="postgres://evcore@127.0.0.1:5433/postgres?sslmode=disable"|' \
  "${settings}"
evcore-setup
systemctl is-active --quiet evcore-postgresql.service \
  && fail "the PostgreSQL of the package runs"
equal "the tokens in the other database" "$(evcore-csms token list | wc -l)" 1
cp -p /root/evcore.env "${settings}"
evcore-setup
services_run
as_own "${postgresql}" pg_ctl -D "${own}" -m immediate stop >/dev/null

step "a queue of your own"
case "${package}" in
  *.deb) apt-get install -y valkey-server ;;
  *.rpm) dnf install -y valkey ;;
esac
runuser -u evcore -- valkey-server --port 6380 \
  --bind 127.0.0.1 --dir /var/tmp --appendonly no --save '' --daemonize yes \
  >/dev/null
sed -i 's|^OCPP_QUEUE_URL=.*|OCPP_QUEUE_URL="redis://127.0.0.1:6380/0"|' \
  "${settings}"
evcore-setup
systemctl is-active --quiet evcore-ocpp-gateway.service \
  || fail "the gateway does not run"
equal "a station on the queue" "$(station CP001)" 101
gateway=https://localhost:9443
equal "a station with its certificate on the queue" \
  "$(station CP003 "${trusted[@]}" --cert /tmp/station.crt \
    --key /tmp/station.key)" 101
gateway=http://localhost:9000
for name in OCPP_API_TOKEN OCPP_DATABASE_URL EVCORE_OIDC_CLIENT_SECRET; do
  grep -qz "^${name}=." "/proc/$(main_pid evcore-ocpp-gateway)/environ" \
    && fail "evcore-ocpp-gateway has ${name}"
done
cp -p /root/evcore.env "${settings}"
evcore-setup
services_run
valkey-cli -p 6380 shutdown nosave || true
equal "a station without a queue server again" "$(station CP001)" 101

step "services of an earlier version"
for name in evcore-queue evcore-ocpp-gateway-tls; do
  systemd-run --quiet --unit="${name}" sleep infinity
done
sed -i 's|^OCPP_QUEUE_URL=.*|OCPP_QUEUE_URL="unix:///run/evcore-queue/queue.sock"|' \
  "${settings}"
output="$(evcore-setup 2>&1)" && fail "evcore-setup takes the old queue"
[[ "${output}" == *"no queue server any more"* ]] \
  || fail "evcore-setup does not explain the old queue: ${output}"
cp -p /root/evcore.env "${settings}"
cp -p /etc/evcore/station-tls.env /root/station-tls.env
echo 'OCPP_STATION_LISTEN_ADDRESS=":9443"' >>/etc/evcore/station-tls.env
output="$(evcore-setup 2>&1)" && fail "evcore-setup takes the old TLS settings"
[[ "${output}" == *"is from an earlier version"* ]] \
  || fail "evcore-setup does not explain the old TLS settings: ${output}"
cp -p /root/station-tls.env /etc/evcore/station-tls.env
evcore-setup
services_run
for name in evcore-queue evcore-ocpp-gateway-tls; do
  systemctl is-active --quiet "${name}.service" && fail "${name} still runs"
done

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
  step "a security fix of PostgreSQL"
  database="$(main_pid evcore-postgresql)"
  apt-get install -y --reinstall "postgresql-${version}"
  [[ "$(main_pid evcore-postgresql)" != "${database}" ]] \
    || fail "the old PostgreSQL still runs"
  answers 401 localhost:8080/v1/stations/CP001
  services_run
fi

step "upgrade the engine"
core="$(main_pid evcore-ocpp)"
upgrade_engine
answers 401 localhost:8080/v1/stations/CP001
services_run
[[ "$(main_pid evcore-ocpp)" != "${core}" ]] || fail "the old engine still runs"

step "start with the host"
for unit in evcore.target evcore-ocpp.service evcore-csms.service \
  evcore-postgresql.service; do
  systemctl is-enabled --quiet "${unit}" \
    || fail "${unit} does not start with the host"
done

step "remove"
remove_package
for service in evcore-postgresql evcore-ocpp evcore-ocpp-gateway evcore-csms \
  ocpp; do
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

  step "install after a purge: the station and the token are still there"
  install_package
  services_run
  grep -q '^CARD-1 ' <<<"$(evcore-csms token list)" || fail "the token is gone"
fi

echo "passed: ${package}"
