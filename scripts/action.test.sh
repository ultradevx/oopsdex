#!/usr/bin/env bash
# Tests how scripts/action.sh turns EXCLUDE into --exclude flags. It runs the real loop and the
# real "check" line of the script, with a stub instead of the Oopsdex binary, so no download and
# no jq is needed. Run it from the main folder of the repo: bash scripts/action.test.sh
set -euo pipefail

script=$(dirname "$0")/action.sh
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

# The loop from "excludes=()" to its "done", and the line that runs check.
loop=$(awk '/^excludes=\(\)$/ { on = 1 } on { print } on && /^done </ { exit }' "$script")
check=$(awk '/check --json/ { print; exit }' "$script")
if [ -z "$loop" ] || [ -z "$check" ]; then
  echo "FAIL: scripts/action.sh has no loop that reads EXCLUDE and no check line with it"
  exit 1
fi

work=$tmp/work
folder=$tmp/project
mkdir "$work" "$folder"
file=stub
# The stub writes its arguments, one per line, and prints an empty list of problems.
cat >"$work/$file" <<'STUB'
#!/usr/bin/env bash
printf '%s\n' "$@" >"$(dirname "$0")/args"
echo '[]'
STUB
chmod +x "$work/$file"

# run sets EXCLUDE to $1 and runs the script's lines the way action.sh does.
run() {
  rm -f "$work/args"
  (
    set -euo pipefail
    exclude=$1
    code=0
    eval "$loop"
    eval "$check"
  )
}

expect=$(printf '%s\n' check --json '--exclude=examples/**' '--exclude=*.min.js' "$folder")

# Two patterns, one with a Windows line break, and an empty line in between.
run "$(printf 'examples/**\r\n\n*.min.js\n')"
got=$(cat "$work/args" 2>/dev/null || echo "no check was run")
if [ "$got" != "$expect" ]; then
  echo "FAIL: EXCLUDE with two patterns gives the wrong arguments: $(echo "$got" | tr '\n' ' ')"
  exit 1
fi

# An empty EXCLUDE adds no flag.
run ""
expect=$(printf '%s\n' check --json "$folder")
got=$(cat "$work/args" 2>/dev/null || echo "no check was run")
if [ "$got" != "$expect" ]; then
  echo "FAIL: empty EXCLUDE gives the wrong arguments: $(echo "$got" | tr '\n' ' ')"
  exit 1
fi

echo "PASS: EXCLUDE becomes --exclude flags in scripts/action.sh"
