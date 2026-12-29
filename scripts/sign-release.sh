#!/usr/bin/env bash
# Signs every file in dist with Sigstore, and checks each signature. The one of <file> is in
# <file>.sigstore.json. There is no secret key: GitHub proves to Sigstore which workflow signs, and
# that name is in the signature. docs/check-a-download.md says how to check it. It needs cosign.
# Usage: scripts/sign-release.sh [<name of a key>]
# With a key, like "test" for test.key and test.pub, it uses that, and nothing goes to the
# internet. This is only for sign.yml, because a signature in our name stays public forever.
set -euo pipefail

key=${1:+$(cd "$(dirname "$1")" && pwd)/$(basename "$1")}
cd "$(dirname "$0")/../dist"

if [ -n "$key" ]; then
  sign=(--key "$key.key" --use-signing-config=false --tlog-upload=false)
  verify=(--key "$key.pub" --insecure-ignore-tlog)
else
  sign=()
  verify=(
    --certificate-identity-regexp '^https://github\.com/ultradevx/oopsdex/\.github/workflows/release\.yml@refs/(heads/main|tags/v[0-9.]+)$'
    --certificate-oidc-issuer https://token.actions.githubusercontent.com
  )
fi

for file in *; do
  case $file in *.sigstore.json) continue ;; esac
  cosign sign-blob --yes ${sign[@]+"${sign[@]}"} --bundle "$file.sigstore.json" "$file" > /dev/null
  cosign verify-blob "${verify[@]}" --bundle "$file.sigstore.json" "$file"
done
