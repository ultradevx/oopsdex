#!/usr/bin/env bash
# Publishes the packages that build.js made, in the order of names.txt. Those that npm already
# has are left out, so it can run again after a failure. npm.yml starts it.
# Usage: scripts/npm/publish.sh names.txt <folder with the packages>
set -euo pipefail

names=$1
packages=$2
if [ -n "${NPM_TOKEN:-}" ]; then
  # npm replaces ${NPM_TOKEN} itself, so the token is never in the file.
  echo '//registry.npmjs.org/:_authToken=${NPM_TOKEN}' > "$HOME/.npmrc"
fi

while read -r name; do
  version=$(node -p 'require(process.argv[1]).version' "$(realpath "$packages/$name/package.json")")
  status=$(curl -sS -o /dev/null -w '%{http_code}' --retry 3 "https://registry.npmjs.org/$name/$version")
  case $status in
    200) echo "$name $version is already on npm."; continue ;;
    404) ;;
    *) echo "npm answered $status for $name. Try again later." >&2; exit 1 ;;
  esac
  npm publish "$packages/$name" --access public --provenance
done < "$names"
