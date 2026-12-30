# Runs one step of a fix on several versions of a program, for the sentences in the handbook that
# name a version. Loaded by run.sh. A case asks for it with a line like this:
#
#   row_2="Node.js 17.9.1 18.0.0 24 newest"
#
# "24" is the newest 24.x, and "newest" is the newest version of all.

# newest_nodejs <start> prints the newest release that starts with this number, or the newest of all
# for "". A release counts after one week, because a bad one is often replaced in its first days.
newest_nodejs() {
  local list=$WORK/versions/nodejs.json
  # Every run asks once, so that it learns about new versions.
  if [ ! -f "$list" ] || [ "$list" -ot "$WORK/started" ]; then
    curl -fsSL --retry 3 -o "$list" https://nodejs.org/dist/index.json || return 1
  fi
  jq -r --arg start "$1" '(now - 7 * 86400 | strftime("%Y-%m-%d")) as $week
    | .[] | select(.date <= $week) | .version[1:]
    | select(test("^[0-9]+[.][0-9]+[.][0-9]+$")) | select($start == "" or startswith($start + "."))' "$list" |
    sort -V | tail -1 | grep .
}

# get_nodejs <version> downloads a version of Node.js with its npm, and checks it against the
# official checksums. It prints the folder with the programs.
get_nodejs() {
  local to=$WORK/versions/nodejs-$1 url=https://nodejs.org/dist/v$1 name
  case $(uname -m) in
    x86_64) name=node-v$1-linux-x64.tar.xz ;;
    aarch64 | arm64) name=node-v$1-linux-arm64.tar.xz ;;
    *) echo "There is no Node.js for this computer." >&2; return 1 ;;
  esac
  if [ ! -d "$to" ]; then
    rm -rf "$to.new"
    mkdir -p "$to.new"
    (
      cd "$to.new" &&
        curl -fsSL --retry 3 -O "$url/$name" -O "$url/SHASUMS256.txt" &&
        awk -v name="$name" '$2 == name' SHASUMS256.txt >sum && [ -s sum ] && sha256sum --quiet --check sum &&
        tar -xJf "$name" --strip-components=1 --exclude='*/include' --exclude='*/share' && rm "$name" SHASUMS256.txt sum &&
        [ "$(bin/node --version)" = "v$1" ]
    ) >&2 || { rm -rf "$to.new"; return 1; }
    mv "$to.new" "$to"
  fi
  echo "$to/bin"
}

# row <function> prints the row of versions for this fix, like "Node.js 17.9.1 newest".
row() { sed -nE "s/^row_${1#*_}=\"(.+)\"\$/\\1/p" "$file"; }

# prove_row <function> runs the cause and this fix on every version of its row. It keeps the
# results in $out/row-<function>: the version, what happened before the fix, and after it. The
# version of the lab itself ran already. A version that can't run it at all has no result: then
# the case fails, because a broken download says nothing about the fix.
prove_row() {
  local repair=$1 results=$out/row-$1 program version bin before
  row "$repair" >"$out/row"
  [ -s "$out/row" ] || return 0
  read -r program versions <"$out/row"
  if [ "$program" != Node.js ]; then fail "rows.sh can't get other versions of $program yet"; return 1; fi
  mkdir -p "$WORK/versions"
  version=$(sed -n "s/^$program //p" "$out/versions-$repair")
  echo "$version|the error|works" >"$results"
  for version in $versions; do
    case $version in
      newest) version=$(newest_nodejs "") ;;
      *.*.*) ;;
      *) version=$(newest_nodejs "$version") ;;
    esac || { fail "couldn't find the newest version of $program"; return 1; }
    if grep -qF "$version|" "$results"; then continue; fi
    bin=$(get_nodejs "$version" 2>"$out/download") || { fail "couldn't get $program $version" "$out/download"; return 1; }
    fresh
    PATH=$bin:$PATH run_case cause cause || { fail "the cause didn't work with $program $version" "$out/cause"; return 1; }
    if PATH=$bin:$PATH run_case try before-row; then before="no error"
    elif found_error "$out/before-row"; then before="the error"
    else before="another error"; fi
    PATH=$bin:$PATH run_case "$repair" "$repair" || { fail "$repair didn't run with $program $version" "$out/$repair"; return 1; }
    if PATH=$bin:$PATH run_case try "after-$repair-$version" && ! found_error "$out/after-$repair-$version" &&
      { ! has works || PATH=$bin:$PATH run_case works "after-$repair-$version"; }; then
      echo "$version|$before|works" >>"$results"
    else
      echo "$version|$before|doesn't work" >>"$results"
    fi
  done
  sort -V -o "$results" "$results"
  sed "s/^\([^|]*\)|[^|]*|/    $repair with $program \1: /" "$results"
  [ "$save" = yes ] || same_row "$repair" "$program"
}

# same_row <function> <program> compares the results with the saved ones. A version that isn't
# saved, like a new one, must work.
same_row() {
  local version after saved
  while IFS='|' read -r version _ after; do
    saved=$(jq -r --arg id "$entry" --arg steps "${1#*_}" --arg version "$version" '
      .[$id][]? | select((.steps // [] | map(tostring) | join("_")) == $steps) | .row // {}
      | if .works | index($version) then "works" elif .fails | index($version) then "doesn'"'"'t work" else empty end' \
      "$REPO/handbook/tested.json")
    if [ "$after" != "${saved:-works}" ]; then
      fail "$1 with $2 $version: the result is \"$after\", but \"${saved:-works}\" was expected. If the new result is right, correct the handbook and run it with --save" "$out/after-$1-$version"
      return 1
    fi
  done <"$out/row-$1"
}

# write_row <function> writes the results into the evidence. go run ./labs/index reads the table.
write_row() {
  local program version before after
  [ -f "$out/row-$1" ] || return 0
  read -r program _ < <(row "$1")
  echo; echo "The same with other versions:"; echo
  echo "| $program | Before | After |"; echo "| --- | --- | --- |"
  while IFS='|' read -r version before after; do echo "| $version | $before | $after |"; done <"$out/row-$1"
  while IFS='|' read -r version _ after; do
    [ "$after" != works ] || continue
    echo; echo "With $program $version it fails:"; shorten "$out/after-$1-$version" 16 | block text
  done <"$out/row-$1"
}
