#!/usr/bin/env bash
# Puts a new version into bucket/oopsdex.json. Scoop on Windows reads that file from main.
# The hashes come from dist/checksums.txt, so run scripts/build-release.sh before.
# Usage: scripts/scoop.sh v0.1.0
set -euo pipefail

version=${1:?give the version, like v0.1.0}
cd "$(dirname "$0")/.."
manifest=bucket/oopsdex.json

hash_of() {
  local hash
  hash=$(awk -v file="$1" '$2 == file { print $1 }' dist/checksums.txt)
  if [[ ! $hash =~ ^[0-9a-f]{64}$ ]]; then
    echo "dist/checksums.txt has no hash for $1." >&2
    return 1
  fi
  echo "$hash"
}

amd64=$(hash_of oopsdex_windows_amd64.exe)
arm64=$(hash_of oopsdex_windows_arm64.exe)
new=$(jq --indent 4 --arg version "${version#v}" --arg amd64 "$amd64" --arg arm64 "$arm64" '
  def url(chip): .autoupdate.architecture[chip].url | gsub("\\$version"; $version);
  .version = $version
  | .architecture["64bit"] = {url: url("64bit"), hash: $amd64}
  | .architecture.arm64 = {url: url("arm64"), hash: $arm64}
' "$manifest")
printf '%s\n' "$new" > "$manifest"
echo "$manifest has $version now."
