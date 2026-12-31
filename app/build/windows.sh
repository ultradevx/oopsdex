#!/usr/bin/env bash
# Builds the installer for Windows in app/dist. This also works on Linux and macOS. It needs Go and
# makensis. With LOOK="100 200", it also builds installers for app/look that always look like at 100% and
# 200% scaling, and that wait a moment while they install. They are only for pictures, see build/windows/try.ps1.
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

# The program for the terminal, for the ones who want it too. It is the same as in a release, see
# scripts/build-release.sh.
(
  cd ..
  GOTOOLCHAIN=$(sed -n 's/^toolchain //p' go.mod)
  export GOTOOLCHAIN
  CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -buildvcs=false \
    -ldflags "-s -w -X main.version=v$version" -o "$work/terminal.exe" .
)
go run ./build/windows/side build/windows/side.png "$work"

out=$PWD/dist/Oopsdex-$version-setup.exe
nsis() {
  makensis -V2 -WX -INPUTCHARSET UTF8 "-DVERSION=$version" "-DPROGRAM=$work/Oopsdex.exe" \
    "-DTERMINAL=$work/terminal.exe" "-DPICTURES=$work" "$@" build/windows/installer.nsi
}
nsis "-DOUT=$out"
for scale in ${LOOK:-}; do
  mkdir -p look
  nsis "-DOUT=$PWD/look/$scale.exe" "-DTRY_DPI=$((scale * 96 / 100))"
done
ls -l dist
