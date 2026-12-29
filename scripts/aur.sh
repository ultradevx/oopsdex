#!/usr/bin/env bash
# Gives the package oopsdex-bin in the AUR of Arch Linux a new version. It changes PKGBUILD and
# .SRCINFO in packaging/aur. The checksums come from checksums.txt, so run
# scripts/build-release.sh before, or give the folder of a downloaded release.
# With --push, it also sends them to the AUR. That needs AUR_SSH_KEY, the private SSH key of an
# account that maintains the package.
# Usage: scripts/aur.sh v0.1.0 [--push] [dist]
set -euo pipefail

version=${1:?give the version, like v0.1.0}
shift
push=false
if [ "${1:-}" = --push ]; then push=true; shift; fi
sums=$(cd "${1:-$(dirname "$0")/../dist}" && pwd)/checksums.txt
cd "$(dirname "$0")/../packaging/aur"

sum_of() {
  local sum
  sum=$(awk -v file="$1" '$2 == file { print $1 }' "$sums")
  if [[ ! $sum =~ ^[0-9a-f]{64}$ ]]; then
    echo "$sums has no checksum for $1." >&2
    return 1
  fi
  echo "$sum"
}
amd64=$(sum_of oopsdex_linux_amd64)
arm64=$(sum_of oopsdex_linux_arm64)
license=$(sha256sum < ../../LICENSE | cut -d' ' -f1)

# As another file first, because sed -i isn't the same on macOS.
sed -e "s/^pkgver=.*/pkgver=${version#v}/" -e "s/^pkgrel=.*/pkgrel=1/" \
  -e "s/^sha256sums=.*/sha256sums=('$license')/" \
  -e "s/^sha256sums_x86_64=.*/sha256sums_x86_64=('$amd64')/" \
  -e "s/^sha256sums_aarch64=.*/sha256sums_aarch64=('$arm64')/" PKGBUILD > PKGBUILD.new
mv PKGBUILD.new PKGBUILD

# The AUR reads .SRCINFO. "makepkg --printsrcinfo" makes the same file, but only Arch Linux has it.
# aur.yml checks that both are equal.
(
  # shellcheck disable=SC1091,SC2154 # the variables come from PKGBUILD
  . ./PKGBUILD
  line() { printf '\t%s = %s\n' "$@"; }
  echo "pkgbase = $pkgname"
  line pkgdesc "$pkgdesc" pkgver "$pkgver" pkgrel "$pkgrel" url "$url"
  for value in "${arch[@]}"; do line arch "$value"; done
  for value in "${license[@]}"; do line license "$value"; done
  line provides "${provides[0]}" conflicts "${conflicts[0]}"
  for value in "${options[@]}"; do line options "$value"; done
  line source "${source[0]}" sha256sums "${sha256sums[0]}"
  line source_x86_64 "${source_x86_64[0]}" sha256sums_x86_64 "${sha256sums_x86_64[0]}"
  line source_aarch64 "${source_aarch64[0]}" sha256sums_aarch64 "${sha256sums_aarch64[0]}"
  printf '\npkgname = %s\n' "$pkgname"
) > .SRCINFO
echo "packaging/aur has $version now."

if [ "$push" = true ]; then
  : "${AUR_SSH_KEY:?is the private SSH key of an account that maintains oopsdex-bin}"
  work=$(mktemp -d)
  trap 'rm -rf "$work"' EXIT
  (umask 077 && printf '%s\n' "$AUR_SSH_KEY" > "$work/key")
  # From https://aur.archlinux.org: so nobody else can answer as the AUR.
  echo "aur.archlinux.org ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIEuBKrPzbawxA/k2g6NcyV5jmqwJ2s+zpgZGZ7tpLIcN" > "$work/hosts"
  export GIT_SSH_COMMAND="ssh -i $work/key -o IdentitiesOnly=yes -o UserKnownHostsFile=$work/hosts -o StrictHostKeyChecking=yes"
  git clone --quiet ssh://aur@aur.archlinux.org/oopsdex-bin.git "$work/aur"
  cp PKGBUILD .SRCINFO "$work/aur/"
  cd "$work/aur"
  git add PKGBUILD .SRCINFO
  if git diff --cached --quiet; then
    echo "The AUR has $version already."
    exit 0
  fi
  git -c user.name="github-actions[bot]" -c user.email="41898282+github-actions[bot]@users.noreply.github.com" \
    commit --quiet --message "$version"
  git push --quiet origin HEAD:master
  echo "The AUR has $version now."
fi
