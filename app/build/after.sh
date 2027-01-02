#!/usr/bin/env bash
# Prints the last release, like 0.30.0, if the version is only for a test (0.0.x). The app then knows that it is newer than
# this release. Without it, "Update" would bring the older release back. Usage: app/build/after.sh <version>
set -euo pipefail
case "${1#v}" in 0.0.*) ;; *) exit 0 ;; esac
git ls-remote --tags --refs https://github.com/ultradevx/oopsdex 'v*' 2> /dev/null |
  sed -n 's|.*refs/tags/v\([0-9]*\.[0-9]*\.[0-9]*\)$|\1|p' | sort -V | tail -n 1 || true
