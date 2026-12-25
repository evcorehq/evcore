#!/usr/bin/env bash
# Installs, upgrades and removes the package on this host, and charges with a
# simulated station. test-package.sh runs it in a container: it deletes the
# database and the settings of EVCore, so never run it on a host you need.
#
# usage: check-install.sh <package file> <PostgreSQL service> <tools folder>
#
# The tools folder holds octane, engine-adapter, test-operator, octane.yml and
# the stories.
set -euo pipefail

package="$1"
postgresql="$2"
tools="$3"
settings=/etc/evcore/evcore.env

case "${package}" in
  *.deb)
    install_package() { dpkg -i "${package}"; }
    upgrade_package() { dpkg -i "${package}"; }
    remove_package() { dpkg -r evcore; }
    ;;
  *.rpm)
    install_package() { rpm -i "${package}"; }
    upgrade_package() { rpm -U --replacepkgs "${package}"; }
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
    -u evcore-csms >&2 || true
  exit 1
}

equal() { [[ "$2" == "$3" ]] || fail "$1: got '$2', want '$3'"; }

token() { sed -n 's/^OCPP_API_TOKEN="\(.*\)"$/\1/p' "${settings}"; }

api() {
  curl --silent --output /dev/null --write-out '%{http_code}' \
    -H "Authorization: Bearer $(token)" "$@"
}

# station prints the HTTP status of a WebSocket handshake. curl keeps the
# open socket until --max-time, so its own exit code says nothing.
station() {
  curl --silent --output /dev/null --write-out '%{http_code}' --max-time 3 \
    --http1.1 -H 'Connection: Upgrade' -H 'Upgrade: websocket' \
    -H 'Sec-WebSocket-Version: 13' \
    -H 'Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==' \
    -H 'Sec-WebSocket-Protocol: ocpp1.6' "localhost:9000/$1" || true
}

services_run() {
  for service in evcore-ocpp evcore-ocpp-gateway evcore-csms; do
    systemctl is-active --quiet "${service}.service" \
      || fail "${service} does not run"
  done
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

step "install without a running PostgreSQL"
systemctl stop "${postgresql}"
output="$(install_package 2>&1)" || fail "install: ${output}"
[[ "${output}" == *"no PostgreSQL answers on this host"* ]] \
  || fail "the install does not say that PostgreSQL is missing: ${output}"
systemctl is-active --quiet evcore-ocpp.service && fail "the core runs"

step "evcore-setup after PostgreSQL starts"
systemctl start "${postgresql}"
evcore-setup
services_run

step "remove, then install with a running PostgreSQL"
remove_package
rm -rf "${settings}"
runuser -u postgres -- psql -d postgres -c 'DROP DATABASE evcore' \
  -c 'DROP ROLE evcore'
install_package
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
for port in 8080 8082; do
  (exec 3<>"/dev/tcp/${address}/${port}") 2>/dev/null \
    && fail "port ${port} answers on ${address}, not only on this host"
done
(exec 3<>"/dev/tcp/${address}/9000") 2>/dev/null \
  || fail "the gateway does not answer on ${address}"

for service in evcore-ocpp-gateway evcore-csms; do
  grep -qz '^OCPP_API_TOKEN=' "/proc/$(main_pid "${service}")/environ" \
    && fail "${service} has the API token"
done

step "tokens"
evcore-csms token set -group FLEET -holder "Ana Silva" CARD-1
evcore-csms token set CARD-2
evcore-csms token remove CARD-2
equal "the tokens" "$(evcore-csms token list | tr -s ' ')" \
  "ID STATUS EXPIRES GROUP HOLDER
CARD-1 Accepted never FLEET Ana Silva"
evcore-csms >/dev/null 2>&1 && fail "evcore-csms without a command serves"

step "charge"
charge

step "a disabled service stays disabled"
systemctl disable --quiet --now evcore-csms.service
evcore-setup
systemctl is-active --quiet evcore-csms.service && fail "the CSMS runs"
systemctl enable --quiet --now evcore-csms.service

step "restart with the target"
core="$(main_pid evcore-ocpp)"
systemctl restart evcore.target
answers 401 localhost:8080/v1/stations/CP001
services_run
[[ "$(main_pid evcore-ocpp)" != "${core}" ]] \
  || fail "the target did not restart the core"

step "upgrade"
before="$(token)"
core="$(main_pid evcore-ocpp)"
upgrade_package
services_run
answers 401 localhost:8080/v1/stations/CP001
equal "the token after an upgrade" "$(token)" "${before}"
[[ "$(main_pid evcore-ocpp)" != "${core}" ]] \
  || fail "the upgrade did not restart the core"

step "start with the host"
systemctl is-enabled --quiet evcore.target evcore-ocpp.service \
  evcore-ocpp-gateway.service evcore-csms.service \
  || fail "the services do not start with the host"

step "remove"
remove_package
for service in evcore-ocpp evcore-ocpp-gateway evcore-csms; do
  systemctl is-active --quiet "${service}.service" && fail "${service} runs"
done
equal "the token after a removal" "$(token)" "${before}"

step "install again: the station and the token are still there"
install_package
services_run
equal "the station after a new install" \
  "$(api localhost:8080/v1/stations/CP001)" 200
grep -q '^CARD-1 ' <<<"$(evcore-csms token list)" || fail "the token is gone"

if [[ "${package}" == *.deb ]]; then
  step "purge"
  dpkg --purge evcore
  [[ ! -e /etc/evcore ]] || fail "the purge left /etc/evcore"
  equal "the database after a purge" "$(runuser -u postgres -- psql -d postgres \
    -XtAc "SELECT count(*) FROM pg_database WHERE datname = 'evcore'")" 1
fi

echo "passed: ${package}"
