#!/usr/bin/env bash
# Builds the Docker image for this computer, and tries it. Run scripts/build-release.sh before.
# Usage: scripts/try-image.sh v0.1.0
set -euo pipefail

version=${1:?give the version, like v0.1.0}
cd "$(dirname "$0")/.."
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
chmod 755 "$work"

stop() { echo "::error::$1"; exit 1; }
image() { docker run --rm --volume "$work:/src" "$@"; }

docker build --quiet --tag oopsdex:try .
size=$(docker image inspect --format '{{.Size}}' oopsdex:try)
echo "The image has $((size / 1000 / 1000)) MB."
[ "$size" -lt 20000000 ] || stop "The image must stay smaller than 20 MB."
[ "$(docker image inspect --format '{{.Config.User}}' oopsdex:try)" = 65532:65532 ] || stop "The image must not run as root."

[ "$(image oopsdex:try version)" = "oopsdex $version" ] || stop "The image has another version."
echo 'console.log("Welcome");' > "$work/app.js"
image oopsdex:try check || stop "This app has no problem."
echo 'db.query("SELECT * FROM users WHERE id=" + req.query.id);' > "$work/app.js"
code=0
found=$(image oopsdex:try check --json) || code=$?
[ "$code" = 1 ] && grep -q security/js/node/sql-injection <<< "$found" || stop "It doesn't find the SQL injection. Exit code $code: $found"
found=$(echo "npm error code ERESOLVE" | image --interactive oopsdex:try explain) || stop "It doesn't explain an error."
grep -q "Fix:" <<< "$found" || stop "It doesn't explain an error: $found"

# This needs the certificates. A test version is older or newer than the newest release.
code=0
said=$(image oopsdex:try update) || code=$?
echo "$said"
[ "$code" -le 1 ] || stop "It can't ask for the newest version."
if [ "$code" = 1 ]; then
  grep -q "docker pull ghcr.io/ultradevx/oopsdex" <<< "$said" || stop "It doesn't say how to update the image."
fi
# Files that it writes belong to the person who starts it.
image --user "$(id -u):$(id -g)" oopsdex:try redact app.js --output safe.log
[ -O "$work/safe.log" ] || stop "The file belongs to somebody else."
echo "The image works."
