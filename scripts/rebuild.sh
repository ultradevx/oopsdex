#!/usr/bin/env bash
# Builds a release again from its tag, and compares every file with the published one, byte by
# byte. It needs Go, Node.js 24 or newer, jq, unzip and curl. docs/check-a-download.md explains it.
# Usage: scripts/rebuild.sh v0.24.0
set -euo pipefail

version=${1:?give the version, like v0.24.0}
cd "$(dirname "$0")/.."
work=$(mktemp -d)
clean() {
  git worktree remove --force "$work/code" 2>/dev/null || true
  rm -rf "$work"
}
trap clean EXIT

# The scripts of the tag build it, in a folder of its own, so this copy stays as it is.
git rev-parse --quiet --verify "refs/tags/$version" >/dev/null || git fetch --quiet origin tag "$version" --no-tags
git worktree add --quiet --detach "$work/code" "refs/tags/$version"
(
  cd "$work/code"
  ./scripts/build-release.sh "$version"
  ./scripts/build-mcpb.sh "$version"
  ./scripts/build-vsix.sh "$version"
  if [ -e scripts/build-browser.sh ]; then ./scripts/build-browser.sh "$version"; fi # older versions have none
  if [ -e scripts/build-data.sh ]; then ./scripts/build-data.sh; fi
) >&2

base=https://github.com/ultradevx/oopsdex/releases/download/$version
mkdir "$work/published"
curl -fsSL --retry 3 -o "$work/published/checksums.txt" "$base/checksums.txt"
bad=0
while read -r _ file; do
  case $file in
    */* | .*) echo "checksums.txt has a strange name: $file" >&2; exit 1 ;;
    Oopsdex-setup*.exe | Oopsdex.dmg | Oopsdex.AppImage | oopsdex-app.*)
      echo "not built  $file (the desktop app needs the tools of its own system)"
      continue
      ;;
    # They need the tools of Linux, and other versions of those can write another package.
    *.deb | *.rpm) echo "not built  $file (it has the Linux program in it)"; continue ;;
  esac
  curl -fsSL --retry 3 -o "$work/published/$file" "$base/$file"
  if [ ! -e "$work/code/dist/$file" ]; then
    echo "missing    $file (this script doesn't build it)"
    bad=1
  elif cmp -s "$work/code/dist/$file" "$work/published/$file"; then
    echo "the same   $file"
  else
    echo "different  $file"
    bad=1
  fi
done < "$work/published/checksums.txt"
if ! cmp -s "$work/code/dist/checksums.txt" <(grep -vE '\.(deb|rpm|dmg|AppImage)$|  Oopsdex-setup(-arm64)?\.exe$' "$work/published/checksums.txt"); then
  echo "different  checksums.txt"
  bad=1
fi
if [ "$bad" = 0 ]; then
  echo "Every file of $version that was built is exactly what the code of $version gives."
fi
exit "$bad"
