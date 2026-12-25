#!/usr/bin/env bash
# The GitHub Action (see action.yml): downloads Oopsdex, runs "oopsdex check" and shows each
# problem at its line. It runs on Linux, macOS (with Bash 3.2) and Windows (with Git Bash).
set -euo pipefail

releases=https://github.com/ultradevx/oopsdex/releases
folder=${FOLDER:-.}
fail=${FAIL:-true}

# escape makes a text safe for a command like "::error::". A line break in the name of a file
# could start another command.
escape() {
  local text=$1
  text=${text//'%'/%25}
  text=${text//$'\r'/%0D}
  printf '%s' "${text//$'\n'/%0A}"
}

stop() { echo "::error title=Oopsdex::$(escape "$1")"; exit 2; }

# On Windows, jq ends its lines with \r\n.
json() { jq -r "$@" | tr -d '\r'; }

case $fail in true | false) ;; *) stop "\"fail\" can be true or false, and not \"$fail\"." ;; esac
case $folder in -*) folder=./$folder ;; esac # not an option of a command
[ -d "$folder" ] || stop "There is no folder called \"$folder\". Is actions/checkout before this step?"
command -v jq >/dev/null || stop "This needs jq. The runners of GitHub have it, so please install it on yours: https://jqlang.org"

# The name of the file, see build-release.sh.
case ${RUNNER_OS:-} in
  Linux) file=oopsdex_linux ;;
  macOS) file=oopsdex_darwin ;;
  Windows) file=oopsdex_windows ;;
  *) stop "Oopsdex doesn't know the system \"${RUNNER_OS:-}\"." ;;
esac
case ${RUNNER_ARCH:-} in
  X64) file=${file}_amd64 ;;
  ARM64) file=${file}_arm64 ;;
  *) stop "There is no Oopsdex for ${RUNNER_OS} on \"${RUNNER_ARCH:-}\"." ;;
esac
if [ "$RUNNER_OS" = Windows ]; then file=$file.exe; fi

# With "uses: ultradevx/oopsdex@v1.2.3", it takes that version. Otherwise the newest one.
version=${ACTION_REF:-}
if ! [[ $version =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  latest=$(curl -fsS --retry 3 -o /dev/null -w '%{redirect_url}' "$releases/latest") || stop "GitHub didn't say which version is the newest. Try it again."
  version=${latest##*/}
fi

work=$(mktemp -d "${RUNNER_TEMP:-/tmp}/oopsdex.XXXXXX")
trap 'rm -rf "$work"' EXIT
for name in "$file" checksums.txt; do
  curl -fsSL --retry 3 -o "$work/$name" "$releases/download/$version/$name" || stop "Couldn't download $name of version $version."
done

# Never start a file that isn't exactly the one of the release.
want=$(awk -v file="$file" '$2 == file { print $1 }' "$work/checksums.txt")
if command -v sha256sum >/dev/null; then sum="sha256sum"; else sum="shasum -a 256"; fi
got=$($sum <"$work/$file" | cut -d' ' -f1)
if [ -z "$want" ] || [ "$got" != "$want" ]; then
  stop "The download of $file doesn't fit checksums.txt of version $version, so it wasn't started."
fi
chmod +x "$work/$file"

code=0
"$work/$file" check --json "$folder" >"$work/problems.json" 2>"$work/error" || code=$?
if [ "$code" -gt 1 ]; then
  message=$(cat "$work/error")
  stop "${message#Error: }"
fi
count=$(json length "$work/problems.json")
echo "Oopsdex $version checked the folder $(printf '%q' "$folder"). Possible problems: $count"
if [ "$count" = 0 ]; then
  echo "That doesn't prove the project is secure: Oopsdex only finds the patterns in its handbook."
  exit 0
fi

# GitHub needs the name of a file from the main folder of the repo.
main=$(pwd -P) here=$(cd "$folder" && pwd -P)
case $here in
  "$main") prefix= ;;
  "$main"/*) prefix=${here#"$main"/}/ ;;
  *) prefix=$here/ ;;
esac
level=error
if [ "$fail" = false ]; then level=warning; fi

json --arg level "$level" --arg prefix "$prefix" '
  def text: gsub("%"; "%25") | gsub("\r"; "%0D") | gsub("\n"; "%0A");
  def property: text | gsub(":"; "%3A") | gsub(","; "%2C");
  .[]
  | ["Risk:", .risk, "", "Fix:", (.fix | split("\n")[] | select(test("^\\s*```") | not)), "",
     "If this line is fine, add a comment to it: oopsdex:ignore and the reason."] as $lines
  | "::\($level) file=\($prefix + .file | property),line=\(.line),title=\("Possible problem: " + .title | property)::\($lines | join("\n") | text)"
' "$work/problems.json"

{
  echo "### Oopsdex found possible problems: $count"
  echo "<pre>"
  json --arg prefix "$prefix" '.[] | "\($prefix + .file):\(.line)  \(.title)" | gsub("[\r\n]+"; " ") | @html' "$work/problems.json"
  echo "</pre>"
} >>"${GITHUB_STEP_SUMMARY:-/dev/null}"
if [ "$count" -gt 10 ]; then
  echo "::notice title=Oopsdex::GitHub shows only the first 10 problems here. The summary of this run has all $count."
fi

[ "$fail" = false ]
