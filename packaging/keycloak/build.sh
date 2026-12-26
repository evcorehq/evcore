#!/usr/bin/env bash
# Puts the Keycloak of the package in build/keycloak/server, and the Java that
# runs it in build/keycloak/java/<architecture>. GoReleaser runs it before the
# packages. It does nothing when these versions are there already.
#
# usage: packaging/keycloak/build.sh
set -euo pipefail

# To ship another version, change it with its checksums. The checksums of
# Java are in the .sha256.txt files of the release.
version=26.8.4
checksum=2668ac3b86df262d3ee1356ab90610606d2648ef7f0cce7b718d62be52e9f9cd

java=25.0.5.1+2
java_amd64=2edef9e4f81ec5ee426d023336d4cfbd7b4644e99884e7a73a6a867b70b17acf
java_arm64=c6161dcfb365024fbfbcda265343d562d6f821c78dd8e7aeaeaf294893f6ff8b

# junixsocket connects Keycloak to the socket of PostgreSQL.
junixsocket=2.11.1
junixsocket_common=152680589a359acd73773e3e7d9d9842007b7b86d8f8e0f828e1f87a81ad5d6a
junixsocket_native=9aa0db38f76b499e36c2b56e7bf5472ceb19ad4d21ebe71b25d1bc81f0336040

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
output="$(cd "${here}/../.." && pwd)/build/keycloak"
stamp="$(sha256sum "${BASH_SOURCE[0]}" | cut -d ' ' -f 1)"

if [[ "$(cat "${output}/stamp" 2>/dev/null)" == "${stamp}" ]]; then
  echo "Keycloak ${version} is built already"
  exit 0
fi

# fetch downloads a file and compares its SHA-256.
fetch() {
  curl --fail --silent --show-error --location --retry 3 --output "$1" "$2"
  sha256sum --check --quiet <<<"$3  $1"
}

rm -rf "${output}"
mkdir -p "${output}/server" "${output}/java/amd64" "${output}/java/arm64"
cd "${output}"

fetch keycloak.tar.gz \
  "https://github.com/keycloak/keycloak/releases/download/${version}/keycloak-${version}.tar.gz" \
  "${checksum}"
tar -xzf keycloak.tar.gz -C server --strip-components 1

for pair in amd64:x64:"${java_amd64}" arm64:aarch64:"${java_arm64}"; do
  IFS=: read -r ours theirs sum <<<"${pair}"
  fetch "java-${ours}.tar.gz" \
    "https://github.com/adoptium/temurin25-binaries/releases/download/jdk-${java/+/%2B}/OpenJDK25U-jre_${theirs}_linux_hotspot_${java/+/_}.tar.gz" \
    "${sum}"
  tar -xzf "java-${ours}.tar.gz" -C "java/${ours}" --strip-components 1
done

maven=https://repo1.maven.org/maven2/com/kohlschutter/junixsocket
fetch "server/providers/junixsocket-common-${junixsocket}.jar" \
  "${maven}/junixsocket-common/${junixsocket}/junixsocket-common-${junixsocket}.jar" \
  "${junixsocket_common}"
fetch junixsocket-native.jar \
  "${maven}/junixsocket-native-common/${junixsocket}/junixsocket-native-common-${junixsocket}.jar" \
  "${junixsocket_native}"

# The jar unpacks its native library to /tmp, where many hosts allow no
# programs. So the library is a file of the package.
for pair in amd64:amd64 arm64:aarch64; do
  unzip -p junixsocket-native.jar \
    "lib/${pair#*:}-Linux-clang/jni/libjunixsocket-native-${junixsocket}.so" \
    >"java/${pair%:*}/lib/libjunixsocket.so"
done

# Keycloak compares the time of each provider with the one at its build. The
# packages keep whole seconds only.
touch -d '2026-01-01 00:00:00 UTC' server/providers/*.jar

# These options cannot change after the build. Health and metrics need a port
# of their own, and the local cache needs no other host.
case "$(uname -m)" in
  x86_64) host=amd64 ;;
  aarch64) host=arm64 ;;
  *) echo "no Java for $(uname -m)" >&2; exit 1 ;;
esac
JAVA_HOME="${output}/java/${host}" server/bin/kc.sh build --db=postgres \
  --http-relative-path=/auth --health-enabled=false --metrics-enabled=false

# Keycloak writes in this folder, and the package is read-only.
rm -rf server/data
ln -s /var/lib/evcore/keycloak server/data

rm -f server/bin/*.bat ./*.tar.gz ./*.jar
echo "${stamp}" >stamp
