#!/usr/bin/env bash
# Puts what a charge needs in a folder: Octane, which simulates the station,
# its stories, the adapter of the conformance kit, which creates the stations
# and the tokens, test-operator, which gives the tokens to the CSMS,
# test-sign-in, which signs a user in and adds the programs, and
# test-certificate, which is a station that gets a certificate.
#
# usage: packaging/test/make-tools.sh <folder>
set -euo pipefail

folder="$1"

# These programs only test the package. They stay out of go.mod, so they
# cannot change the versions of the programs in it.
octane=github.com/evcorehq/octane@v0.1.2-0.20261225182645-68671271d968
conformance=github.com/evcorehq/ocpp-conformance@v0.0.0-20261225211320-9f5b5658016d

# Each story needs the ones before it.
stories=(
  v16/station_connection_established
  v16/boot_sequence_accepted
  v16/transaction_pluginfirst_accepted
  v16/transaction_stop_accepted
  v201/chargingstation_connection_established
  v201/chargingstation_boot_accepted
  v201/transaction_cablefirst_accepted
  v201/transaction_stop_local
  v201/metervalues_sampled_ended
)

source_of() { go mod download -json "$1" | sed -n 's/^\t"Dir": "\(.*\)",$/\1/p'; }

CGO_ENABLED=0 GOBIN="${folder}" go install "${octane%@*}/cmd/octane@${octane#*@}"
CGO_ENABLED=0 GOBIN="${folder}" go install \
  "${conformance%@*}/cmd/engine-adapter@${conformance#*@}"

CGO_ENABLED=0 go build -C "$(dirname "${BASH_SOURCE[0]}")/../../backend" \
  -o "${folder}/" ./scripts/test-operator ./scripts/test-sign-in \
  ./scripts/test-certificate

install -m 0644 "$(source_of "${conformance}")/rig/octane.yml" "${folder}/octane.yml"
scenarios="$(source_of "${octane}")/scenarios"
for story in "${stories[@]}"; do
  install -D -m 0644 "${scenarios}/${story}.story" "${folder}/stories/${story}.story"
done
