#!/bin/bash
# Run from the verified, administrator-controlled package directory.
set -euo pipefail
export PATH=/usr/sbin:/usr/bin:/sbin:/bin
umask 077
die() { printf '%s\n' "$*" >&2; exit 1; }
[[ $# == 2 && $EUID == 0 ]] || die "Usage: sudo bash deploy/linux/stage.sh SERVER CLIENT_CIDR"
[[ $(uname -m) == x86_64 && -d /run/systemd/system && -x /usr/sbin/sshd ]] || die "Requires Ubuntu 24.04 x64, systemd and OpenSSH Server."
. /etc/os-release
[[ $ID == ubuntu && $VERSION_ID == 24.04 ]] || die "Only Ubuntu 24.04 is supported in this preview."
[[ -x bin/labgate && -f deploy/linux/labgate.service ]] || die "Run from the package root."
rules=$(./bin/labgate plan "$1" "$2")
[[ $(./bin/labgate version) == 'LabGate 0.1.0-preview.2' ]] || die "Wrong binary version."
[[ -d /home && ! -L /home && $(stat -c %u /home) == 0 ]] || die "Check /home."
[[ -z $(find /home -maxdepth 0 -perm /022 -print) ]] || die "Shared writable /home is unsupported."
for tool in useradd usermod groupadd chpasswd systemctl getent id; do
  command -v "$tool" >/dev/null || die "Missing $tool"
done
for name in labjoin labmembers; do
  for db in passwd group; do
    if getent "$db" "$name" >/dev/null; then die "Already present: $db $name"
    else [[ $? == 2 ]] || die "Could not check $db"; fi
  done
done
dir=/usr/local/libexec/labgate
unit=/etc/systemd/system/labgate.service
for path in "$dir" "$unit" /etc/labgate /var/lib/labgate /run/labgate /usr/lib/systemd/system/labgate.service /etc/systemd/system/labgate.service.d; do
  [[ ! -e $path && ! -L $path ]] || die "Already present: $path"
done
# Every change below is additive. On interruption leave the account expired.
trap 'echo "Staging interrupted. Inspect the partial installation before retrying." >&2' ERR
install -d -o root -g root -m 0755 "$dir" /var/lib/labgate /etc/labgate
install -o root -g root -m 0755 bin/labgate "$dir/labgate"
groupadd --system labmembers
useradd --system --user-group --no-create-home --home-dir /var/lib/labgate \
  --shell "$dir/labgate" labjoin
# Ubuntu useradd --system may ignore --expiredate. Set and verify separately.
usermod --expiredate 1970-01-02 labjoin
getent shadow labjoin | awk -F: '$1 == "labjoin" && $2 ~ /^[!*]/ && $8 == 1 { ok=1 } END { exit !ok }' || die "Gate lock verification failed."
[[ $(id -G labjoin) == "$(id -g labjoin)" && $(id -u labjoin) != 0 ]] || die "Unexpected gate privileges."
gid=$(getent group labmembers | cut -d: -f3)
printf '%s %s %s %s %s\n' "$1" "$2" "$(id -u labjoin)" "$(id -g labjoin)" "$gid" > /etc/labgate/settings
printf '%s\n' "$rules" > /etc/labgate/sshd.fragment
chmod 0644 /etc/labgate/settings /etc/labgate/sshd.fragment
install -o root -g root -m 0644 deploy/linux/labgate.service "$unit"
systemctl daemon-reload
echo "Staged. labjoin remains expired. SSH configuration is unchanged."
echo "Review /etc/labgate/sshd.fragment and follow docs/LINUX.en.md or docs/LINUX.md."
