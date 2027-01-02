#!/usr/bin/env bash
# Tries our list for apt like somebody at home, and like somebody who wants to cheat. Only for a computer that nobody
# needs, as root: it installs Oopsdex, and changes the lists of apt.
# Usage: scripts/try-apt.sh <folder from scripts/apt.sh, made for http://localhost:8123> [<package>...]
set -euo pipefail

folder=$(cd "${1:?give the folder}" && pwd)
shift
packages=("${@:-oopsdex}")
list=/etc/apt/sources.list.d/oopsdex.sources
work=$(mktemp -d)
cp -R "$folder" "$work/apt"
python3 -m http.server --directory "$work/apt" --bind 127.0.0.1 8123 > "$work/log" 2>&1 & server=$!
trap 'kill $server; rm -rf "$work" "$list" /var/lib/apt/lists/localhost*' EXIT
for _ in $(seq 50); do curl -fs http://localhost:8123/oopsdex.sources > /dev/null && break; sleep 0.1; done

ok() { echo "ok: $1"; }
wrong() { echo "It fails: $1" >&2; exit 1; }
# Only our list, so that no other one can hide a mistake.
ours=(-o "Dir::Etc::SourceList=$list" -o "Dir::Etc::SourceParts=/dev/null" -o APT::Get::List-Cleanup=0)
refresh() { rm -rf /var/lib/apt/lists/localhost*; apt-get "${ours[@]}" -o APT::Update::Error-Mode=any update > "$work/says" 2>&1; }

curl -fsSL http://localhost:8123/oopsdex.sources > "$list"
refresh || { cat "$work/says"; wrong "apt reads the list"; }
ok "apt reads the list"
! grep -q '^W:' "$work/says" || { cat "$work/says"; wrong "apt has no warning"; }
ok "apt has no warning"
apt-get update > /dev/null 2>&1 || true # for what our packages need
for package in "${packages[@]}"; do
  DEBIAN_FRONTEND=noninteractive apt-get install -y "$package" > "$work/says" 2>&1 || { cat "$work/says"; wrong "apt installs $package"; }
  apt-cache policy "$package" | grep -q 'http://localhost:8123' || wrong "$package comes from our list"
  ok "apt installs $(dpkg-query --showformat '${Package} ${Version}' --show "$package")"
done
case " ${packages[*]} " in *" oopsdex "*) oopsdex version ;; esac

# Somebody changes the list, but can't sign it.
at=$work/apt/dists/stable
cp "$at/InRelease" "$work/InRelease"
sed -i 's/^Origin: Oopsdex/Origin: Somebody/' "$at/InRelease"
! refresh || wrong "apt refuses a changed list"
ok "apt refuses a changed list"
# Somebody signs it with another key.
"$(dirname "$0")/apt-key.sh" "$work/other" > /dev/null
mkdir -m 700 "$work/keys"
gpg --homedir "$work/keys" --batch --quiet --import "$work/other"
rm "$at/InRelease"
gpg --homedir "$work/keys" --batch --quiet --clearsign --output "$at/InRelease" "$at/Release"
gpgconf --homedir "$work/keys" --kill all
! refresh || wrong "apt refuses another key"
ok "apt refuses another key"
cp "$work/InRelease" "$at/InRelease"
refresh || wrong "the real list works again"
# Somebody changes a package.
apt-get remove -y "${packages[0]}" > /dev/null 2>&1
apt-get clean
for file in "$work"/apt/pool/*.deb; do printf x | dd of="$file" bs=1 seek=5000 conv=notrunc status=none; done
! apt-get install -y "${packages[0]}" > "$work/says" 2>&1 || wrong "apt refuses a changed package"
grep -q 'Hash Sum mismatch\|hash sum mismatch' "$work/says" || { cat "$work/says"; wrong "apt says why"; }
ok "apt refuses a changed package"
