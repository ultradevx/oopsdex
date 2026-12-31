#!/usr/bin/env bash
# Builds the installer for Windows in app/dist. This also works on Linux and macOS. It needs Go and
# makensis.
# Usage: app/build/windows.sh v0.1.0
set -euo pipefail

version=${1:?give the version, like v0.1.0}
version=${version#v}
cd "$(dirname "$0")/.."
work=$(mktemp -d)
trap 'rm -rf "$work" rsrc_windows_amd64.syso' EXIT
mkdir -p dist

# The icon, the version and the manifest. Go puts a .syso file into the program by itself.
go run github.com/tc-hib/go-winres@v0.3.3 make --in build/windows/winres.json --out rsrc --arch amd64 \
  --file-version "$version.0" --product-version "$version.0"
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -tags production -trimpath \
  -ldflags "-s -w -H windowsgui -X main.version=$version" -o "$work/Oopsdex.exe" .

out=$PWD/dist/Oopsdex-$version-setup.exe
makensis -V2 -WX "-DVERSION=$version" "-DPROGRAM=$work/Oopsdex.exe" "-DOUT=$out" build/windows/installer.nsi
ls -l dist
