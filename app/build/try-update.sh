#!/usr/bin/env bash
# Tries the button "Update" with real files: the installed app gets the new one from a server on this computer, and the new
# one opens. The release itself has no way to use another server than GitHub, so a test does what the button does.
# Only for a computer that nobody needs. Usage: app/build/try-update.sh <version> <new .dmg or .AppImage> <installed app>
set -euo pipefail
cd "$(dirname "$0")/.."

version=${1#v} file=$(realpath "$2") place=$3
case "$file" in
  *.dmg) kind=app program="$place/Contents/MacOS/Oopsdex" old="$place/old" ;;
  *.AppImage) kind=appimage program=$place old=$place ;;
  *) echo "It can't try $file."; exit 1 ;;
esac
if [ $kind = appimage ]; then printf '#!/bin/sh\necho 0.0.0\n' > "$place" && chmod +x "$place"; else touch "$old"; fi

REAL_FILE=$file REAL_PLACE=$place REAL_VERSION=$version REAL_KIND=$kind go test -count=1 -run '^TestReal$' -v ./internal/newer

check() { # check <text> <command>
  local what=$1
  shift
  if "$@"; then echo "ok: $what"; else echo "It fails: $what"; exit 1; fi
}
[ $kind = app ] || check "the new file is there" cmp "$file" "$place"
[ $kind = appimage ] || check "the old app is gone" [ ! -e "$old" ]
[ $kind = appimage ] || check "nobody changed the new one" codesign --verify --deep --strict "$place"
check "it is the new version" [ "$("$program" --version)" = "$version" ]
check "nothing else is next to it" [ -z "$(find "$(dirname "$place")" -maxdepth 1 -name '.*Oopsdex*')" ]
sleep 10
# A second one gives its order to the first one and ends. Without a first one, there would be nothing to quit.
runs() { pgrep -x 'oopsdex-app|Oopsdex' > /dev/null; }
check "the new one is open" runs
"$program" --quit
for _ in $(seq 40); do runs || break; sleep 0.5; done
if runs; then echo "It doesn't end."; exit 1; fi
