#!/usr/bin/env bash
# Tests the .rpm on a virtual machine with Rocky Linux 9. Enterprise Linux has
# SELinux on, and a container has no SELinux. It needs Go, KVM, qemu-system-x86,
# qemu-utils and cloud-image-utils.
#
# usage: packaging/test/test-package-vm.sh <package file> <evcore-ocpp package file>
set -euo pipefail

if [[ $# -ne 2 || "$1" != *.rpm || "$2" != *.rpm ]]; then
  echo "usage: packaging/test/test-package-vm.sh <.rpm file> <evcore-ocpp .rpm file>" >&2
  exit 2
fi

package="$1"
engine="$2"
folder="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
images=https://dl.rockylinux.org/pub/rocky/9/images/x86_64
image=Rocky-9-GenericCloud.latest.x86_64.qcow2

work="$(mktemp -d)"
stop() {
  [[ ! -e "${work}/pid" ]] || kill "$(<"${work}/pid")" || true
  rm -rf "${work}"
}
trap stop EXIT

mkdir "${work}/tools"
"${folder}/make-tools.sh" "${work}/tools"

curl --fail --silent --show-error --location --retry 3 \
  --output "${work}/${image}" "${images}/${image}" \
  --output "${work}/${image}.CHECKSUM" "${images}/${image}.CHECKSUM"
# The checksum file can name the image by its version.
checksum="$(sha256sum "${work}/${image}")"
grep -qF "${checksum%% *}" "${work}/${image}.CHECKSUM" || {
  echo "the image does not match its checksum" >&2
  exit 1
}
qemu-img resize -q "${work}/${image}" 20G

ssh-keygen -q -t ed25519 -N '' -f "${work}/key"
cat >"${work}/user-data" <<TEXT
#cloud-config
disable_root: false
ssh_authorized_keys:
  - $(<"${work}/key.pub")
TEXT
cloud-localds "${work}/seed.img" "${work}/user-data"

port=2222
qemu-system-x86_64 -machine accel=kvm -cpu host -smp 2 -m 4096 \
  -drive "file=${work}/${image},if=virtio" \
  -drive "file=${work}/seed.img,if=virtio,format=raw" \
  -nic "user,model=virtio-net-pci,hostfwd=tcp:127.0.0.1:${port}-:22" \
  -display none -daemonize -pidfile "${work}/pid"

options=(-i "${work}/key" -o StrictHostKeyChecking=accept-new -o LogLevel=ERROR
  -o "UserKnownHostsFile=${work}/known_hosts" -o ConnectTimeout=5)
on_host() { ssh "${options[@]}" -p "${port}" root@127.0.0.1 "$@"; }

for _ in $(seq 60); do
  on_host true 2>/dev/null && break
  sleep 2
done
on_host cloud-init status --wait

[[ "$(on_host getenforce)" == Enforcing ]] || {
  echo "SELinux is not on" >&2
  exit 1
}

scp -q -r "${options[@]}" -P "${port}" "${work}/tools" \
  "${folder}/check-install.sh" root@127.0.0.1:/root/
scp -q "${options[@]}" -P "${port}" "${package}" root@127.0.0.1:/root/evcore.rpm
scp -q "${options[@]}" -P "${port}" "${engine}" root@127.0.0.1:/root/ocpp.rpm

# Enterprise Linux 9 has PostgreSQL 13, and 16 as a module.
on_host dnf module enable -y postgresql:16
status=0
on_host bash /root/check-install.sh /root/evcore.rpm /root/ocpp.rpm /root/tools || status=$?

echo "--- the services, with their SELinux domains"
on_host "ps -eo label,args | grep -E 'evcore|ocpp|postgres' | grep -v grep" || true

denied() {
  on_host "ausearch --input-logs -m avc -ts boot | grep -o 'avc: .*' \
    | sed -E 's/ (pid|ino)=[0-9]+//g' | sort | uniq -c" || true
}
echo "--- what SELinux denied"
denied

# The first denial stops a service. Without the limits, and without the rules
# that hide a denial, the log has all of them.
if [[ "${status}" != 0 ]]; then
  echo "--- what SELinux denies to the whole setup"
  on_host "semodule -DB; setenforce 0; evcore-setup" || true
  denied
fi
[[ "${status}" == 0 ]]
