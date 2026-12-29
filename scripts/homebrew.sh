#!/usr/bin/env bash
# Writes the formula for Homebrew, which "brew install ultradevx/oopsdex/oopsdex" reads from the
# repo ultradevx/homebrew-oopsdex. The checksums come from checksums.txt, so run
# scripts/build-release.sh before, or give the folder of a downloaded release.
# With --push, it also sends the formula to that repo. This needs HOMEBREW_DEPLOY_KEY, the private
# part of a deploy key of that repo which can write.
# Usage: scripts/homebrew.sh v0.1.0 [--push] [dist]
set -euo pipefail

version=${1:?give the version, like v0.1.0}
shift
push=false
if [ "${1:-}" = --push ]; then push=true; shift; fi
cd "$(dirname "$0")/.."
folder=${1:-dist}
formula=$folder/oopsdex.rb

sum_of() {
  local sum
  sum=$(awk -v file="$1" '$2 == file { print $1 }' "$folder/checksums.txt")
  if [[ ! $sum =~ ^[0-9a-f]{64}$ ]]; then
    echo "$folder/checksums.txt has no checksum for $1." >&2
    return 1
  fi
  echo "$sum"
}
text=$(cat packaging/homebrew/oopsdex.rb)
text=${text//'{VERSION}'/${version#v}}
for file in darwin_arm64 darwin_amd64 linux_arm64 linux_amd64; do
  sum=$(sum_of "oopsdex_$file")
  text=${text//"{SHA256_$file}"/$sum}
done
printf '%s\n' "$text" > "$formula"
echo "$formula has $version."

if [ "$push" = true ]; then
  : "${HOMEBREW_DEPLOY_KEY:?is the private part of a deploy key of ultradevx/homebrew-oopsdex}"
  work=$(mktemp -d)
  trap 'rm -rf "$work"' EXIT
  (umask 077 && printf '%s\n' "$HOMEBREW_DEPLOY_KEY" > "$work/key")
  # GitHub says over HTTPS which keys its SSH server has, so nobody else can answer as GitHub.
  curl -fsS --retry 3 https://api.github.com/meta | jq -r '.ssh_keys[] | "github.com " + .' > "$work/hosts"
  export GIT_SSH_COMMAND="ssh -i $work/key -o IdentitiesOnly=yes -o UserKnownHostsFile=$work/hosts -o StrictHostKeyChecking=yes"
  git clone --quiet git@github.com:ultradevx/homebrew-oopsdex.git "$work/tap"
  mkdir -p "$work/tap/Formula"
  cp "$formula" "$work/tap/Formula/oopsdex.rb"
  cd "$work/tap"
  git add Formula/oopsdex.rb
  if git diff --cached --quiet; then
    echo "Homebrew has $version already."
    exit 0
  fi
  git -c user.name="github-actions[bot]" -c user.email="41898282+github-actions[bot]@users.noreply.github.com" \
    commit --quiet --message "oopsdex ${version#v}"
  git push --quiet origin HEAD
  echo "Homebrew has $version now."
fi
