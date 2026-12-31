#!/usr/bin/env bash
# Tries "Uninstall Oopsdex" on Linux or macOS: it starts the app with its window, puts a file into the quarantine, and
# removes everything. Then nothing with the name of Oopsdex may be left in the home folder.
# Only for a computer that nobody needs: it deletes the settings of Oopsdex and its quarantine.
# Usage: app/build/try-remove.sh <program> [<what must be gone too, like the .app>]
set -euo pipefail

program=${1:?give the program}
gone=${2:-}
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
(cd "$(dirname "$0")/../.." && go build -o "$work/terminal" .)

if [ "$(uname)" = Darwin ]; then
  places=("$HOME/Library")
  trash=$HOME/.Trash
else
  places=("$HOME/.config" "$HOME/.cache" "$HOME/.local")
  trash=$HOME/.local/share/Trash/files
fi
# Not the trash: this is where the app itself goes.
left() { find "${places[@]}" -iname '*oopsdex*' -not -path '*/Trash/*' -not -path '*/go-build/*' 2> /dev/null | sort; }

check() { # check <text> <command>
  local what=$1
  shift
  if "$@"; then echo "ok: $what"; else echo "It fails: $what"; exit 1; fi
}
nothing() { [ -z "$(left)" ] || { left; return 1; }; }
until_ok() { for _ in $(seq 60); do if "$@" > /dev/null 2>&1; then return 0; fi; sleep 0.5; done; "$@"; }
ended() { ! kill -0 "$pid" 2> /dev/null; }
quarantine() { # quarantine <name>: puts a new file there
  echo "this is $1" > "$work/$1"
  "$work/terminal" guard --quarantine "$work/$1" --yes > /dev/null
  [ ! -e "$work/$1" ]
}

start() { # opens the app, and it makes its files
  "$program" --window & pid=$!
  sleep 10
  check "it runs" kill -0 $pid
  left
  check "it made files" some
}
some() { [ -n "$(left)" ]; }
find_one() { [ -n "$(find "${places[@]}" -path "$1" 2> /dev/null)" ]; }
all=(--settings --known)

check "Oopsdex was never here before" nothing

if [ -z "$gone" ]; then # otherwise the first one would already remove the program too
  echo "---- Keep the file, without an open app ----"
  start
  "$program" --quit
  check "it ends" until_ok ended
  check "a file is in the quarantine" quarantine one
  "$program" --remove=keep "${all[@]}" | tee "$work/says"
  check "it says where the file is" grep -q "Files are still in the quarantine: /" "$work/says"
  check "a text explains it" find_one '*oopsdex/READ ME.txt'
  check "the file is still there" find_one '*oopsdex/quarantine/*.kept'
  left

  echo "---- Delete the file, with an open app ----"
  start
  "$program" --remove=delete "${all[@]}"
  check "it ends by itself" until_ok ended
  check "nothing is left" until_ok nothing
fi

echo "---- Bring the file back, with an open app ----"
start
check "a file is in the quarantine" quarantine two
"$program" --remove=back "${all[@]}"
check "it ends by itself" until_ok ended
check "nothing is left" until_ok nothing
check "the file is back" grep -q "this is two" "$work/two"
if [ -n "$gone" ]; then
  check "$gone is gone" [ ! -e "$gone" ]
  ls "$trash" 2> /dev/null || echo "(nobody may look into the trash here)"
fi
