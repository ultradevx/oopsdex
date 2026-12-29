#!/usr/bin/env bash
# Updates editors/vscode/CHANGELOG.md with the given version and date.
# Usage: scripts/update-changelog.sh v0.1.0 "2024-01-15"
set -euo pipefail

version=${1:?give the version, like v0.1.0}
date=${2:-$(date +%Y-%m-%d)}

file=editors/vscode/CHANGELOG.md
# As another file first, because sed -i isn't the same on macOS.
sed "s/^## Unreleased$/## ${version} - ${date}/" "$file" > "$file.new"
mv "$file.new" "$file"
