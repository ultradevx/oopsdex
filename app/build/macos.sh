#!/usr/bin/env bash
# Builds Oopsdex for macOS in app/dist: a .dmg with an app for Macs with Apple and with Intel chips.
# It only works on a Mac, with Go and the command line tools of Xcode.
# Usage: app/build/macos.sh v0.1.0
set -euo pipefail

version=${1:?give the version, like v0.1.0}
version=${version#v}
cd "$(dirname "$0")/.."
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir -p dist
after=$(build/after.sh "$version")
app=$work/dmg/Oopsdex.app
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"

export MACOSX_DEPLOYMENT_TARGET=13.0 # the same as in Info.plist
for arch in arm64 amd64; do
  GOARCH=$arch CGO_ENABLED=1 CC="clang -arch ${arch/amd64/x86_64}" go build -tags production -trimpath \
    -ldflags "-s -w -X main.version=$version -X main.after=$after" -o "$work/$arch" .
done
lipo -create -output "$app/Contents/MacOS/Oopsdex" "$work/arm64" "$work/amd64"

sed "s/VERSION/$version/" build/macos/Info.plist > "$app/Contents/Info.plist"
plutil -lint "$app/Contents/Info.plist"
icons=$work/Oopsdex.iconset
mkdir "$icons"
for size in 16 32 128 256; do
  sips -z $size $size build/icon.png --out "$icons/icon_${size}x$size.png" > /dev/null
  sips -z $((size * 2)) $((size * 2)) build/icon.png --out "$icons/icon_${size}x$size@2x.png" > /dev/null
done
iconutil --convert icns --output "$app/Contents/Resources/Oopsdex.icns" "$icons"

# "-" is a signature without a name. Macs with Apple chips start nothing without a signature. The first
# start still needs a click in the settings of macOS, because Apple doesn't know the maker.
codesign --force --deep --sign - "$app"
codesign --verify --deep --strict "$app"

ln -s /Applications "$work/dmg/Applications"
hdiutil create -volname Oopsdex -srcfolder "$work/dmg" -format UDZO -ov "dist/Oopsdex-$version.dmg"
ls -l dist
