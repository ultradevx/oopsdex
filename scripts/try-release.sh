#!/usr/bin/env bash
# Starts the programs that build-release.sh and build-mcpb.sh made, before they are published:
# they must know their version and find a problem. It can only start those for this computer,
# and looks at how the others were built.
# Usage: scripts/try-release.sh v0.1.0
set -euo pipefail

version=${1:?give the version, like v0.1.0}
cd "$(dirname "$0")/../dist"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir "$work/app"
echo 'db.query("SELECT * FROM users WHERE id=" + req.query.id);' > "$work/app/app.js"

try() {
  local said found code=0
  said=$("$1" version)
  if [ "$said" != "oopsdex $version" ]; then
    echo "::error::$1 says \"$said\", not \"oopsdex $version\"."
    exit 1
  fi
  found=$("$1" check --json "$work/app") || code=$?
  if [ "$code" != 1 ] || ! grep -q security/js/node/sql-injection <<< "$found"; then
    echo "::error::$1 doesn't find the SQL injection. Exit code $code: $found"
    exit 1
  fi
  echo "$1 works"
}

sha256sum --check --strict --quiet checksums.txt
try "./oopsdex_$(go env GOOS)_$(go env GOARCH)"
unzip -q oopsdex.mcpb -d "$work/bundle"
try "$work/bundle/server/oopsdex-linux"
for target in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64; do
  file=oopsdex_${target/\//_}
  [ "${target%/*}" = windows ] && file=$file.exe
  built=$(go version -m "$file")
  if ! grep -q "GOOS=${target%/*}\$" <<< "$built" || ! grep -q "GOARCH=${target#*/}\$" <<< "$built"; then
    echo "::error::$file isn't a program for $target."
    exit 1
  fi
done
