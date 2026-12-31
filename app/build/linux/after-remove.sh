#!/bin/sh
# Runs after somebody removed the package, not after an update. Removes the entry that starts
# Oopsdex with the computer for each user who turned it on. It runs as that user, so it can't touch
# the files of somebody else.
case ${1:-} in
  remove | 0) ;; # the words of .deb and .rpm
  *) exit 0 ;;
esac
profile=/etc/apparmor.d/oopsdex-app # see after-install.sh
if [ -f $profile ]; then
  apparmor_parser --remove $profile > /dev/null 2>&1 || true
  rm -f $profile
fi
getent passwd | while IFS=: read -r user _ id _ _ home _; do
  [ "$id" = 0 ] || [ "$id" -ge 1000 ] || continue
  entry=$home/.config/autostart/oopsdex-app.desktop
  [ -f "$entry" ] || continue
  # An AppImage of Oopsdex has the same entry with another file. That one stays.
  # shellcheck disable=SC2016 # the other shell reads $1
  runuser -u "$user" -- sh -c 'grep -q "^Exec=/usr/bin/oopsdex-app " "$1" && rm -f "$1"' sh "$entry" < /dev/null || true
done
exit 0
