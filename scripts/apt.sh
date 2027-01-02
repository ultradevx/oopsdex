#!/usr/bin/env bash
# Makes the package list for apt, so that "sudo apt install oopsdex" works on Ubuntu, Debian and others like them. The
# website publishes it at https://oopsdex.com/apt/, see website.yml. It has the four .deb files of the newest release:
# the program for the terminal and the app, for Intel and ARM.
#
# apt only trusts what our key signed. APT_SIGNING_KEY is its private part, from scripts/apt-key.sh. Without it, nothing
# is made, and the website has no list.
# It needs: curl, gpg and apt-ftparchive (from apt-utils).
# Usage: scripts/apt.sh <folder> [<address of the folder>] [<address of the release>]
set -euo pipefail

folder=${1:?give a new folder, like website/public/apt}
address=${2:-https://oopsdex.com/apt}
release=${3:-https://github.com/ultradevx/oopsdex/releases/latest/download}
if [ -z "${APT_SIGNING_KEY:-}" ]; then
  echo "There is no secret APT_SIGNING_KEY, so there is no list for apt."
  exit 0
fi
[ ! -e "$folder" ] || { echo "$folder is there already." >&2; exit 1; }

work=$(mktemp -d)
trap 'gpgconf --homedir "$work/keys" --kill all 2> /dev/null || true; rm -rf "$work"' EXIT
mkdir -m 700 "$work/keys"
gpg=(gpg --homedir "$work/keys" --batch --quiet --no-tty)
"${gpg[@]}" --import <<< "$APT_SIGNING_KEY"
key=$("${gpg[@]}" --list-secret-keys --with-colons | awk -F: '$1 == "fpr" { print $10; exit }')
[[ $key =~ ^[0-9A-F]{40}$ ]] || { echo "APT_SIGNING_KEY isn't a private key." >&2; exit 1; }

# The files of the release, and each one must be exactly the one in its checksums.txt.
get() { curl --fail --location --silent --show-error --retry 3 --output "$2" "$1"; }
get "$release/checksums.txt" "$work/checksums.txt"
mkdir -p "$work/apt/pool"
grep -E ' (oopsdex_[0-9][0-9A-Za-z.~+-]*_(amd64|arm64)|oopsdex-app(-arm64)?)\.deb$' "$work/checksums.txt" > "$work/wanted"
[ "$(wc -l < "$work/wanted")" = 4 ] || { echo "The release doesn't have the four .deb files:" >&2; cat "$work/wanted" >&2; exit 1; }
while read -r _ name; do get "$release/$name" "$work/apt/pool/$name"; done < "$work/wanted"
(cd "$work/apt/pool" && sha256sum --check --quiet --strict "$work/wanted")
# A new version needs a new name. Otherwise a cache in between could give somebody the old file for the new list.
for file in "$work"/apt/pool/oopsdex-app*.deb; do
  read -r version chip < <(dpkg-deb --showformat '${Version} ${Architecture}\n' --show "$file")
  mv "$file" "$work/apt/pool/oopsdex-app_${version}_$chip.deb"
done

cd "$work/apt"
for chip in amd64 arm64; do
  mkdir -p "dists/stable/main/binary-$chip"
  apt-ftparchive --arch "$chip" packages pool > "dists/stable/main/binary-$chip/Packages"
  [ "$(grep -c '^Package: oopsdex' "dists/stable/main/binary-$chip/Packages")" = 2 ] || { echo "The list for $chip isn't complete." >&2; exit 1; }
  gzip --keep --best --no-name "dists/stable/main/binary-$chip/Packages"
done
apt-ftparchive -o APT::FTPArchive::Release::Origin=Oopsdex -o APT::FTPArchive::Release::Label=Oopsdex \
  -o APT::FTPArchive::Release::Suite=stable -o APT::FTPArchive::Release::Codename=stable \
  -o APT::FTPArchive::Release::Architectures="amd64 arm64" -o APT::FTPArchive::Release::Components=main \
  release dists/stable > "$work/Release"
mv "$work/Release" dists/stable/Release
"${gpg[@]}" --local-user "$key" --clearsign --output dists/stable/InRelease dists/stable/Release
"${gpg[@]}" --local-user "$key" --armor --detach-sign --output dists/stable/Release.gpg dists/stable/Release

# One file that people add once. Our public key is in it, and apt uses it only for this list.
{
  echo "# The list of Oopsdex, https://oopsdex.com"
  echo "Types: deb"
  echo "URIs: $address"
  echo "Suites: stable"
  echo "Components: main"
  echo "Signed-By:"
  "${gpg[@]}" --armor --export "$key" | sed 's/^$/./; s/^/ /'
} > oopsdex.sources
cd - > /dev/null
mkdir -p "$(dirname "$folder")"
mv "$work/apt" "$folder"
chmod -R u=rwX,go=rX "$folder"
echo "$folder has the list for apt: $(find "$folder/pool" -name '*.deb' -printf '%f ')"
