#!/usr/bin/env bash
# Writes the files that winget on Windows needs for a version, and prints links that add them to
# microsoft/winget-pkgs in the browser. docs/ARCHITECTURE.md says what to do with the links.
# The hashes come from the checksums.txt of the release.
# Usage: scripts/winget.sh v0.24.0 <folder with checksums.txt>
set -euo pipefail

version=${1:?give the version, like v0.24.0}
folder=${2:?give the folder with checksums.txt}
if [[ ! $version =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  echo "$version isn't a version like v0.24.0." >&2
  exit 1
fi
number=${version#v}

hash_of() {
  local hash
  hash=$(awk -v file="$1" '$2 == file { print toupper($1) }' "$folder/checksums.txt")
  if [[ ! $hash =~ ^[0-9A-F]{64}$ ]]; then
    echo "$folder/checksums.txt has no hash for $1." >&2
    return 1
  fi
  echo "$hash"
}

amd64=$(hash_of oopsdex_windows_amd64.exe)
arm64=$(hash_of oopsdex_windows_arm64.exe)
place=manifests/u/ultradevx/oopsdex/$number
mkdir -p "$folder/$place"

# head_of <type> writes the lines that all three files start with.
head_of() {
  echo "# yaml-language-server: \$schema=https://aka.ms/winget-manifest.$1.1.10.0.schema.json"
  echo
  echo "PackageIdentifier: ultradevx.oopsdex"
  echo "PackageVersion: $number"
}

{
  head_of version
  cat << EOF
DefaultLocale: en-US
ManifestType: version
ManifestVersion: 1.10.0
EOF
} > "$folder/$place/ultradevx.oopsdex.yaml"

{
  head_of installer
  cat << EOF
InstallerType: portable
Commands:
- oopsdex
Installers:
- Architecture: x64
  InstallerUrl: https://github.com/ultradevx/oopsdex/releases/download/$version/oopsdex_windows_amd64.exe
  InstallerSha256: $amd64
- Architecture: arm64
  InstallerUrl: https://github.com/ultradevx/oopsdex/releases/download/$version/oopsdex_windows_arm64.exe
  InstallerSha256: $arm64
ManifestType: installer
ManifestVersion: 1.10.0
EOF
} > "$folder/$place/ultradevx.oopsdex.installer.yaml"

{
  head_of defaultLocale
  cat << EOF
PackageLocale: en-US
Publisher: ultradevx
PublisherUrl: https://github.com/ultradevx
PublisherSupportUrl: https://github.com/ultradevx/oopsdex/issues
PackageName: Oopsdex
PackageUrl: https://oopsdex.ultradevx.dev/
License: MIT
LicenseUrl: https://github.com/ultradevx/oopsdex/blob/main/LICENSE
ShortDescription: Finds possible security problems in your code and signs of malware on your computer. Explains errors, and how to fix them. Checks your code offline.
Moniker: oopsdex
Tags:
- cli
- debugging
- developer-tools
- errors
- logs
- security
ReleaseNotesUrl: https://github.com/ultradevx/oopsdex/releases/tag/$version
ManifestType: defaultLocale
ManifestVersion: 1.10.0
EOF
} > "$folder/$place/ultradevx.oopsdex.locale.en-US.yaml"

# GitHub fills in the name and the text of a new file from its address. The first link makes a copy
# of the repository in your account, with the branch patch-1. The other two files go into that one.
repo=microsoft/winget-pkgs branch=master
for file in ultradevx.oopsdex.installer.yaml ultradevx.oopsdex.locale.en-US.yaml ultradevx.oopsdex.yaml; do
  echo "https://github.com/$repo/new/$branch?filename=$place/$file&value=$(jq -sRr @uri "$folder/$place/$file")"
  repo=ultradevx/winget-pkgs branch=patch-1
done
