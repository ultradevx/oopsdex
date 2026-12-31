#!/bin/sh
# Runs after somebody installed the .deb. Older versions of AppArmor can't read the file, and don't
# need it either.
set -e
profile=/etc/apparmor.d/oopsdex-app
if [ "$1" = configure ] && [ -d /etc/apparmor.d ] && command -v apparmor_parser > /dev/null &&
  apparmor_parser --skip-kernel-load --skip-cache /usr/share/oopsdex-app/apparmor > /dev/null 2>&1; then
  cp /usr/share/oopsdex-app/apparmor $profile
  apparmor_parser --replace $profile > /dev/null 2>&1 || true # without a running AppArmor, there is nothing to do
fi
