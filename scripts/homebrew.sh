#!/usr/bin/env bash
# Writes Formula/oopsdex.rb (the program for the terminal) and Casks/oopsdex-app.rb (the app for macOS) for a version.
# Homebrew reads both from main, after: brew tap ultradevx/oopsdex https://github.com/ultradevx/oopsdex
# The checksums come from checksums.txt, so run scripts/build-release.sh and scripts/app-files.sh before, or give the
# folder of a downloaded release.
# Usage: scripts/homebrew.sh v0.1.0 [dist]
set -euo pipefail

version=${1:?give the version, like v0.1.0}
cd "$(dirname "$0")/.."
sums=${2:-dist}/checksums.txt

# Each file is ready before the first one changes, so a missing checksum never leaves half of it.
fill() { # fill <template>
  local text name sum left="\{SHA256_([A-Za-z0-9_.-]+)\}"
  text=$(cat "$1")
  text=${text//'{VERSION}'/${version#v}}
  while [[ $text =~ $left ]]; do
    name=${BASH_REMATCH[1]}
    case $name in darwin_* | linux_*) file=oopsdex_$name ;; *) file=$name ;; esac
    sum=$(awk -v file="$file" '$2 == file { print $1 }' "$sums")
    if [[ ! $sum =~ ^[0-9a-f]{64}$ ]]; then
      echo "$sums has no checksum for $file." >&2
      return 1
    fi
    text=${text//"{SHA256_$name}"/$sum}
  done
  printf '%s\n' "$text"
}
formula=$(fill packaging/homebrew/oopsdex.rb)
cask=$(fill packaging/homebrew/oopsdex-app.rb)
mkdir -p Formula Casks
printf '%s\n' "$formula" > Formula/oopsdex.rb
printf '%s\n' "$cask" > Casks/oopsdex-app.rb
echo "Formula/oopsdex.rb and Casks/oopsdex-app.rb have $version now."
