#!/usr/bin/env bash
# Collects the files of the desktop app for a release in dist/, with names that stay the same in each
# version, so that a link to the newest one never changes. It stops if one is missing. app.yml builds
# the files, and runs this in each pull request too, so a wrong name shows before a release.
# Usage: scripts/app-files.sh v0.1.0 <folder with the files>
set -euo pipefail

version=${1:?give the version, like v0.1.0}
version=${version#v}
from=${2:?give the folder with the files}
from=$(cd "$from" && pwd)
cd "$(dirname "$0")/.."
mkdir -p dist

take() {
  if [ ! -s "$from/$1" ]; then
    echo "::error::The app has no file $1."
    exit 1
  fi
  cp "$from/$1" "dist/$2"
  echo "$2"
}
take "Oopsdex-$version-setup.exe" Oopsdex-setup.exe
take "Oopsdex-$version-arm64-setup.exe" Oopsdex-setup-arm64.exe
take "Oopsdex-$version.dmg" Oopsdex.dmg
take "Oopsdex-$version-x86_64.AppImage" Oopsdex.AppImage
take "oopsdex-app_${version}_amd64.deb" oopsdex-app.deb
take "oopsdex-app-$version-1.x86_64.rpm" oopsdex-app.rpm
take "oopsdex-app_${version}_arm64.deb" oopsdex-app-arm64.deb
take "oopsdex-app-$version-1.aarch64.rpm" oopsdex-app-arm64.rpm
