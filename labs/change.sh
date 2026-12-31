# A silent change: the same code does something else after an update, and there is no error.
# Loaded by run.sh. A case has code, measure and fix_1, see labs/README.md.

# The apps where a change is measured. The names are the ones of "hits" in the handbook.
change_apps=(updated synced new)
app_name() {
  case $1 in
    old) echo "The old version" ;;
    updated) echo "an updated app" ;;
    synced) echo "an updated app with the new config files" ;;
    new) echo "a new app" ;;
  esac
}

# setup_old_app makes the app with the old version once.
setup_old_app() {
  [ ! -d "$WORK/$lab/old" ] || return 0
  mkdir -p "$WORK/$lab/old"
  step "$WORK/$lab/old" "$file" setup_old >"$out/setup-old" 2>&1 && return
  rm -rf "$WORK/$lab/old"; fail "the old version couldn't be set up" "$out/setup-old"
}

# start_app <old|updated|synced|new> makes a fresh app with the code of the case. The code is there
# before the update, as in a real project. update can look at $KIND, if it isn't the same for all apps.
start_app() {
  local from=$WORK/$lab/old
  export KIND=$1
  [ "$1" != new ] || from=$base
  stop_all; rm -rf "$app"; cp -a "$from" "$app"
  run_case code "code-$1" || { fail "the code didn't work in $(app_name "$1")" "$out/code-$1"; return 1; }
  [[ $1 == updated || $1 == synced ]] || return 0
  run_case update "update-$1" || { fail "the update didn't work" "$out/update-$1"; return 1; }
  [ "$1" != synced ] || run_case new_config config || { fail "the new config files couldn't be copied" "$out/config"; return 1; }
}

# measure_app <name of the output> runs the measurement. An error, or a line in the error log, is
# not a silent change.
measure_app() {
  run_case measure "$1" || { fail "the measurement failed ($1)" "$out/$1"; return 1; }
  run_case no_error "log-$1" || { fail "this change isn't silent, there is an error ($1)" "$out/log-$1"; return 1; }
  run_case versions "versions-$1" || { fail "the versions are missing" "$out/versions-$1"; return 1; }
}

prove_change() {
  local kind repair
  hit=()
  export NEW_APP=$base
  setup_old_app && start_app old && measure_app old || return 1
  for kind in "${change_apps[@]}"; do
    start_app "$kind" && measure_app "$kind" || return 1
    cmp -s "$out/old" "$out/$kind" || hit+=("$kind")
  done
  local want got
  want=$("$OOPSDEX" show --json "$entry" | jq -r '.hits[]' | sort)
  got=$(for kind in "${hit[@]}"; do app_name "$kind"; done | sort)
  [ "$want" = "$got" ] || { fail "it hits other apps than the handbook says" <(printf 'In the handbook:\n%s\nIn the test:\n%s\n' "$want" "$got"); return 1; }
  for kind in "${hit[@]}"; do
    for repair in $(repairs); do
      start_app "$kind" || return 1
      run_case "$repair" "$repair" || { fail "$repair didn't work" "$out/$repair"; return 1; }
      measure_app "after-$repair-$kind" || return 1
      cmp -s "$out/old" "$out/after-$repair-$kind" ||
        { fail "$repair doesn't bring back the old result in $(app_name "$kind")" "$out/after-$repair-$kind"; return 1; }
    done
  done
}

# write_change writes the page. go run ./labs/index reads it.
write_change() {
  local part=4 kind repair number numbers
  echo; echo "## 1. The code of the project"; part "$file" code | block sh
  echo; echo "## 2. Measure what it does"; part "$file" measure | block sh
  echo; echo "## 3. $(app_name old)"
  echo; echo "Ran with $(together <"$out/versions-old")."; shorten "$out/old" | block text
  for kind in "${change_apps[@]}"; do
    echo; echo "## $part. The new version in $(app_name "$kind")"; part=$((part + 1))
    echo; echo "Ran with $(together <"$out/versions-$kind")."
    if cmp -s "$out/old" "$out/$kind"; then echo "The result is the same:"; else echo "The result is different, and there is no error:"; fi
    shorten "$out/$kind" | block text
  done
  for repair in $(repairs); do
    numbers=$(tr -cd '0-9_' <<<"$repair" | tr _ ' ')
    for kind in "${hit[@]}"; do
      echo; echo "## $part. $(steps_name "$numbers") in $(app_name "$kind")"; part=$((part + 1))
      for number in ${numbers:-all}; do echo; quote_step "$number"; done
      echo; part "$file" "$repair" | block sh
      echo; echo "Ran with $(together <"$out/versions-after-$repair-$kind")."
      echo "The result is the one of the old version again:"; shorten "$out/after-$repair-$kind" | block text
    done
  done
}
