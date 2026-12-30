#!/usr/bin/env bash
# Builds dist/oopsdex.json, the handbook with its tests for the tools of other people.
# docs/data.md explains the file. Run it after build-release.sh. It needs all commits, because the
# date in the file is the one of the newest change.
# Usage: scripts/build-data.sh
set -euo pipefail

cd "$(dirname "$0")/.."
GOTOOLCHAIN=$(sed -n 's/^toolchain //p' go.mod)
export GOTOOLCHAIN
mkdir -p dist
go run ./website -data dist
cat dist/oopsdex.json.sha256 >> dist/checksums.txt
rm dist/oopsdex.json.sha256 # a release has all of them in checksums.txt
