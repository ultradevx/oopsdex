#!/usr/bin/env bash
# Builds dist/oopsdex.vsix, the extension for VS Code. Run it after build-release.sh. It changes
# the version in package.json and CHANGELOG.md of the extension.
# Usage: scripts/build-vsix.sh v0.1.0
set -euo pipefail

version=${1:?give the version, like v0.1.0}
cd "$(dirname "$0")/.."
GOTOOLCHAIN=$(sed -n 's/^toolchain //p' go.mod)
export GOTOOLCHAIN
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

# The time of the commit instead of now, so that everybody gets the same file.
time=$(git log -1 --format=%ct)
./scripts/update-changelog.sh "$version" "$(TZ=UTC git log -1 --format=%cd --date=format-local:%Y-%m-%d)"
(
  cd editors/vscode
  npm ci
  npm version "${version#v}" --no-git-tag-version --allow-same-version
  npx vsce package --no-dependencies --out "$work/oopsdex.vsix"
)
# vsce writes down when it packed the files, so they are packed again.
unzip -q "$work/oopsdex.vsix" -d "$work/files"
rm -f dist/oopsdex.vsix
go run ./scripts/pack dist/oopsdex.vsix "$work/files" "$time"
(cd dist && sha256sum oopsdex.vsix >> checksums.txt)
