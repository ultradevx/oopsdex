#!/usr/bin/env bash
# Proves handbook entries on real apps. See labs/README.md.
#
#   labs/run.sh                          every lab
#   labs/run.sh laravel                  one lab
#   labs/run.sh laravel/missing-app-key  one case
#   labs/run.sh --save laravel           also write the evidence to labs/evidence/
set -uo pipefail

LABS=$(cd "$(dirname "$0")" && pwd)
REPO=$(dirname "$LABS")
WORK=${LABS_WORK:-${TMPDIR:-/tmp}/oopsdex-labs}
export LABS REPO WORK

save=no
wanted=()
for arg in "$@"; do
  if [ "$arg" = --save ]; then save=yes; else wanted+=("$arg"); fi
done
if [ ${#wanted[@]} -eq 0 ]; then
  for file in "$LABS"/*/setup.sh; do wanted+=("$(basename "$(dirname "$file")")"); done
fi

mkdir -p "$WORK"
touch "$WORK/started"
source "$LABS/rows.sh"
(cd "$REPO" && go build -o "$WORK/oopsdex" .) || exit 2
export OOPSDEX=$WORK/oopsdex

# step <folder> <case file> <function> runs one function of a case in the app.
# Each step is its own process, so "set -e" works and its servers are stopped.
step() {
  (cd "$1" && env -u BASH_ENV bash -euo pipefail -c 'source "$LABS/lib.sh"; source "$1"; "$2"' step "$2" "$3")
}

# run_case <function> runs it in the app of this case and keeps the output in
# $out/<name>.
run_case() {
  local result=0
  step "$app" "$file" "$1" >"$out/$2" 2>&1 || result=$?
  clean "$out/$2"
  return $result
}

# part <case file> <function> prints the commands inside a function.
part() {
  sed -n "/^$2() {\$/,/^}\$/p" "$1" | sed '1d;$d; s/^  //'
}

# clean removes colors, and the paths of this computer.
clean() {
  sed -i -e 's/\x1b\[[0-9;]*[a-zA-Z]//g' -e "s#$app#/app#g" -e "s#$WORK#/labs#g" -e "s#$HOME#~#g" "$1"
}

# shorten keeps the first and the last lines of a long output.
shorten() {
  cat "$1" |
    # cut counts bytes, so it can leave a part of a letter like ═. iconv removes that part.
    grep -v '^[[:space:]]*$' | cut -c1-220 | iconv -c -f UTF-8 -t UTF-8 | awk -v max="${2:-25}" '
      { line[NR] = $0 }
      END {
        if (NR <= max) { head = NR; tail = 0 } else { tail = int(max / 2); head = max - tail }
        for (i = 1; i <= head; i++) print line[i]
        if (NR > max) print "… (" NR - max " more lines) …"
        for (i = NR - tail + 1; i <= NR; i++) if (tail) print line[i]
      }'
}

block() { # block <language> prints standard input as a Markdown code block
  printf '````%s\n' "$1"; cat; printf '````\n'
}

fail() {
  echo "✗ $lab/$name: $1"
  shorten "${2:-/dev/null}" 40 | sed 's/^/    /'
  return 1
}

# problems prints every possible security problem in the app as JSON. "check" exits
# with 1 when it finds something, which isn't a failure here.
problems() { "$OOPSDEX" check --json "$app" || [ $? -eq 1 ]; }

source "$LABS/change.sh"

found_error() { "$OOPSDEX" explain --json "$1" | jq -e --arg id "$entry" 'any(.[]; .id == $id)' >/dev/null; }
found_problem() { problems | jq -e --arg id "$entry" 'any(.[]; .id == $id)' >/dev/null; }

# repairs lists the functions of a case that apply the fix. "fix_2" does step 2 of the fix
# in the handbook, and "fix_1_3" does steps 1 and 3 together. In a security case they are
# called "safe_2". "fix" and "safe" don't say which step they do.
repairs() { sed -nE 's/^((fix|safe)(_[0-9]+)*)\(\) \{$/\1/p' "$file"; }

# fresh starts again with a new copy of the app.
fresh() { stop_all; rm -rf "$app"; cp -a "$base" "$app"; }

# break_app breaks the app and checks that the error is really there.
break_app() {
  run_case cause cause || { fail "the cause didn't work" "$out/cause"; return 1; }
  if run_case try before; then
    fail "there should be an error, but there is none" "$out/before"; return 1
  fi
  found_error "$out/before" || { fail "Oopsdex doesn't recognize this error" "$out/before"; return 1; }
}

prove_error() {
  local repair first=yes
  for repair in $(repairs); do
    [ "$first" = yes ] || fresh
    first=no
    break_app || return 1
    run_case "$repair" "$repair" || { fail "$repair didn't work" "$out/$repair"; return 1; }
    run_case try "after-$repair" || { fail "there is still an error after $repair" "$out/after-$repair"; return 1; }
    if found_error "$out/after-$repair"; then
      fail "the same error is still there after $repair" "$out/after-$repair"; return 1
    fi
    if has works; then
      run_case works works || { fail "the app doesn't do its job after $repair" "$out/works"; return 1; }
    fi
    run_case versions "versions-$repair" || { fail "the versions are missing" "$out/versions-$repair"; return 1; }
    prove_row "$repair" || return 1
  done
}

# attack_app adds the unsafe code, and checks that the attack works and that Oopsdex finds it.
attack_app() {
  run_case unsafe unsafe || { fail "the unsafe code couldn't be added" "$out/unsafe"; return 1; }
  run_case works works || { fail "the app doesn't work with the unsafe code" "$out/works"; return 1; }
  run_case attack before || { fail "the attack doesn't work on the unsafe code" "$out/before"; return 1; }
  found_problem || { fail "Oopsdex doesn't find the unsafe code"; return 1; }
  problems | jq -r --arg id "$entry" '.[] | select(.id == $id) | "\(.file):\(.line)\n  \(.text)"' >"$out/found"
}

prove_problem() {
  local repair first=yes
  for repair in $(repairs); do
    [ "$first" = yes ] || fresh
    first=no
    attack_app || return 1
    run_case "$repair" "$repair" || { fail "$repair didn't work" "$out/$repair"; return 1; }
    run_case works works || { fail "the app doesn't work after $repair" "$out/works"; return 1; }
    if run_case attack "after-$repair"; then
      fail "the attack still works after $repair" "$out/after-$repair"; return 1
    fi
    if found_problem; then fail "Oopsdex still reports the code after $repair"; return 1; fi
    run_case versions "versions-$repair" || { fail "the versions are missing" "$out/versions-$repair"; return 1; }
  done
}

has() { grep -q "^$1() {\$" "$file"; }

# steps_exist checks that the handbook has the steps in the names of the functions.
steps_exist() {
  local repair number
  [ -n "$(repairs)" ] || { fail "it needs a function like fix_1, with the number of the step in the handbook"; return 1; }
  for repair in $(repairs); do
    for number in $(tr -cd '0-9_' <<<"$repair" | tr _ ' '); do
      [ -n "$(handbook_step "$number")" ] || { fail "$repair: the fix in the handbook has no step $number"; return 1; }
    done
  done
}

# handbook_step <number> prints a step of the fix, as it is in the handbook now. "all" prints the
# whole fix.
handbook_step() {
  "$OOPSDEX" show --json "$entry" | jq -r .fix | awk -v want="$1" '
    /^[0-9]+\. / { inside = ($1 == want ".") }
    /^[^ 0-9]/ { inside = 0 }
    inside || want == "all" { print }'
}

# relevant <function> keeps the versions that say something about this fix: the first one, and
# the programs that the case names, without its other fixes. The handbook doesn't count: it also
# talks about programs that the case doesn't use.
relevant() {
  local line name first=yes about
  about=$(awk -v keep="$1() {" '/^(fix|safe)[_0-9]*\(\) \{$/ { other = $0 != keep } !other; /^}$/ { other = 0 }' "$file")
  while read -r line; do
    name=${line% *}
    name=${name//[^a-zA-Z0-9]/.} # the code of a Rust app writes "tower-http" as tower_http
    if [ "$first" = yes ] || grep -qiP "(?<![a-z0-9-])$name(?![a-z0-9-])" <<<"$about"; then echo "$line"; fi
    first=no
  done
}

together() { paste -sd, | sed 's/,/, /g'; }

# steps_name <numbers> is the heading for these steps, like " 1 3".
steps_name() {
  case $1 in
    " "*" "*) echo "Steps$(sed 's/\([0-9]\) /\1, /g; s/, \([0-9]*\)$/ and \1/' <<<"$1") of the fix" ;;
    " "*) echo "Step$1 of the fix" ;;
    *) echo "The fix" ;;
  esac
}

# quote_step <number> prints a step of the handbook as a quote.
quote_step() { handbook_step "$1" | sed -e :a -e '/^\n*$/{$d;N;ba' -e '}' | sed 's/^/> /; s/ *$//'; }

# write_repairs writes one part per function that applies the fix. go run ./labs/index
# reads these parts, so keep its test right if you change the text.
write_repairs() { # write_repairs <number of the first part> <what the test showed>
  local part=$1 shown=$2 repair numbers number
  for repair in $(repairs); do
    numbers=$(tr -cd '0-9_' <<<"$repair" | tr _ ' ') # like " 1 3"
    echo; echo "## $part. $(steps_name "$numbers")"
    for number in ${numbers:-all}; do echo; quote_step "$number"; done
    echo
    part "$file" "$repair" | block sh
    echo; echo "Ran with $(relevant "$repair" <"$out/versions-$repair" | together)."
    echo "$shown:"; shorten "$out/after-$repair" 12 | block text
    write_row "$repair"
    part=$((part + 1))
  done
}

write_evidence() {
  local title first with to="$LABS/evidence/$entry.md"
  first=$(repairs | head -1)
  if [ "$kind" = change ]; then
    with=$(cat "$out"/versions-* | sort -u | together)
  else
    with=$(relevant "$first" <"$out/versions-$first" | together)
  fi
  title=$("$OOPSDEX" show "$entry" | head -1)
  mkdir -p "$(dirname "$to")"
  {
    echo "# $title"
    echo
    echo "Tested on $(date -u +%F) with $with."
    echo "Written by \`labs/run.sh\`. Don't edit this file, change the case instead."
    if [ "$kind" = change ]; then
      write_change
    elif [ "$kind" = error ]; then
      echo; echo "## 1. Cause the error"; part "$file" cause | block sh
      echo; echo "## 2. Run the app"; part "$file" try | block sh
      echo; echo "It fails with the real error:"; shorten "$out/before" | block text
      echo; echo "## 3. What Oopsdex says"
      "$OOPSDEX" explain --json "$out/before" | jq -r '.[] | "❌ \(.title)\n   \(.text)"' >"$out/said"; shorten "$out/said" | block text
      write_repairs 4 "The error is gone"
    else
      echo; echo "## 1. The unsafe code"; part "$file" unsafe | block sh
      echo; echo "## 2. Attack it"; part "$file" attack | block sh
      echo; echo "The attack works:"; shorten "$out/before" | block text
      echo; echo "## 3. What Oopsdex finds"; shorten "$out/found" | block text
      write_repairs 4 "The attack fails, the app still works, and Oopsdex no longer reports the code"
    fi
  } >"$to"
}

# stop_all stops the servers of the current case, like MySQL, and waits until they have ended:
# until then, they still write into the app. The trap does it too when somebody stops this script
# with Ctrl+C.
run=$WORK/none
stop_all() {
  local file pid pids=()
  for file in "$run"/*.pid; do
    pid=$(cat "$file" 2>/dev/null)
    [ -n "$pid" ] || continue
    pids+=(-p "$pid")
    kill "$pid" 2>/dev/null
    # PostgreSQL waits for its open connections, until it gets this. MySQL ignores it.
    kill -INT "$pid" 2>/dev/null
  done
  [ ${#pids[@]} -gt 0 ] || return 0
  for _ in $(seq 100); do
    # Z is a program that has ended, but whose parent hasn't noticed it yet.
    ps -o stat= "${pids[@]}" 2>/dev/null | grep -qv '^Z' || return 0
    sleep 0.1
  done
}
trap stop_all EXIT
trap 'exit 130' INT TERM HUP

passed=0 failed=0
for want in "${wanted[@]}"; do
  lab=${want%%/*}
  export LAB=$lab
  base=$WORK/$lab/app
  export APP=$base PORT=0
  if [ ! -f "$LABS/$lab/setup.sh" ]; then echo "There is no lab called $lab."; exit 2; fi
  if [ ! -d "$base" ]; then
    echo "Setting up the $lab app…"
    mkdir -p "$base"
    if ! step "$base" "$LABS/$lab/setup.sh" setup >"$WORK/$lab/setup.log" 2>&1; then
      tail -30 "$WORK/$lab/setup.log"; rm -rf "$base"; echo "✗ $lab: the app couldn't be set up"; exit 1
    fi
  fi
  if [ "$want" = "$lab" ]; then files=("$LABS/$lab"/cases/*.sh); else files=("$LABS/$lab/cases/${want#*/}.sh"); fi
  number=0
  for file in "${files[@]}"; do
    name=$(basename "$file" .sh)
    [ -f "$file" ] || { echo "There is no case called $lab/$name."; exit 2; }
    number=$((number + 1))
    entry=$(sed -n 's/^entry=//p' "$file")
    kind=error; [[ $entry == security/* ]] && kind=problem; [[ $entry == updates/* ]] && kind=change
    run=$WORK/$lab/cases/$name app=$run/app out=$run/out
    rm -rf "$run"; mkdir -p "$out"; cp -a "$base" "$app"
    # Every lab has its own ports, so several labs can run at the same time.
    export PORT=$((10000 + $(cksum <<<"$lab" | cut -d' ' -f1) % 200 * 100 + number * 2)) APP=$app
    if steps_exist && "prove_$kind"; then
      echo "✓ $lab/$name"; passed=$((passed + 1))
      if [ "$save" = yes ]; then write_evidence; fi
      proven=yes
    else
      failed=$((failed + 1))
      proven=no
    fi
    stop_all
    # The copies are big. Only the app of a failed case stays, to look at it.
    if [ "$proven" = yes ]; then rm -rf "$app"; fi
  done
done

if [ "$save" = yes ]; then (cd "$REPO" && go run ./labs/index) || exit 2; fi
echo "$passed proven, $failed failed"
[ "$failed" -eq 0 ]
