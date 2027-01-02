#!/usr/bin/env bash
# Hands the packages that build.js made to npm, in the order of names.txt. Nobody gets them before one of us says yes on
# npm, with the second step of the login: npm wants that from security tools. Those that are already on npm are left out,
# so it can run again after a failure. npm.yml starts it.
# Usage: scripts/npm/publish.sh names.txt <folder with the packages>
set -euo pipefail

names=$1
packages=$2
if [ -n "${NPM_TOKEN:-}" ]; then
  # npm replaces ${NPM_TOKEN} itself, so the token is never in the file.
  echo '//registry.npmjs.org/:_authToken=${NPM_TOKEN}' > "$HOME/.npmrc"
fi

while read -r name; do
  # The whole path: npm reads "packages/oopsdex" as the repository github.com/packages/oopsdex.
  folder=$(realpath "$packages/$name")
  version=$(node -p 'require(process.argv[1]).version' "$folder/package.json")
  status=$(curl -sS -o /dev/null -w '%{http_code}' --retry 3 "https://registry.npmjs.org/$name/$version")
  case $status in
    200) echo "$name $version is already on npm."; continue ;;
    404) ;;
    *) echo "npm answered $status for $name. Try again later." >&2; exit 1 ;;
  esac
  npm stage publish "$folder" --access public --provenance < /dev/null
done < "$names"
