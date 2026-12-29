#!/usr/bin/env bash
# Builds dist/oopsdex-browser.zip, the extension for Chrome and Firefox, with the newest handbook
# in it. Run it after build-release.sh.
# Usage: scripts/build-browser.sh v0.1.0
set -euo pipefail

version=${1:?give the version, like v0.1.0}
cd "$(dirname "$0")/.."
GOTOOLCHAIN=$(sed -n 's/^toolchain //p' go.mod)
export GOTOOLCHAIN
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

cd editors/browser
cp background.js box.html box.css box.js markdown.js "$work"
cd ../..
jq --arg version "${version#v}" '.version = $version' editors/browser/manifest.json > "$work/manifest.json"
cp bot/search.js LICENSE "$work"
cp editors/vscode/images/icon.png "$work/icon.png"
go run ./editors/browser/handbook > "$work/handbook.json"

mkdir -p dist
rm -f dist/oopsdex-browser.zip
# The time of the commit instead of now, so that everybody gets the same file.
go run ./scripts/pack dist/oopsdex-browser.zip "$work" "$(git log -1 --format=%ct)"
(cd dist && sha256sum oopsdex-browser.zip >> checksums.txt)
