#!/usr/bin/env bash
# Checks a project in Azure Pipelines (see azure.yml) and in Bitbucket Pipelines: downloads
# Oopsdex, runs "oopsdex check" and shows each problem at its line. docs/azure-and-bitbucket.md says
# how to use it. It runs on Linux, macOS (with Bash 3.2) and Windows (with Git Bash).
set -euo pipefail

releases=https://github.com/ultradevx/oopsdex/releases
folder=${OOPSDEX_FOLDER:-.}
version=${OOPSDEX_VERSION:-latest}
fail=$(printf '%s' "${OOPSDEX_FAIL:-false}" | tr '[:upper:]' '[:lower:]') # Azure writes True

if [ -n "${BITBUCKET_COMMIT:-}" ]; then system=bitbucket; else system=azure; fi

# Azure looks for "##vso[" everywhere in the log, and runs what comes after it. The name of a file
# could have that, so nothing prints it like this.
harmless() { sed -e 's/##/# #/g' -e 's/##/# #/g'; } # twice, for "###"

stop() {
  if [ "$system" = azure ]; then printf '##vso[task.logissue type=error]'; fi
  printf 'Oopsdex: %s\n' "$1" | tr '\r\n' '  ' | harmless; echo
  exit 2
}

# On Windows, jq ends its lines with \r\n.
json() { jq -r "$@" | tr -d '\r'; }

case $fail in true | false) ;; *) stop "\"fail\" can be true or false, and not \"$fail\"." ;; esac
case $folder in -*) folder=./$folder ;; esac # not an option of a command
[ -d "$folder" ] || stop "there is no folder called \"$folder\"."
command -v jq >/dev/null || stop "this needs jq. Please install it: https://jqlang.org"

# The name of the file, see scripts/build-release.sh.
case $(uname -s) in
  Linux) file=oopsdex_linux end= ;;
  Darwin) file=oopsdex_darwin end= ;;
  MINGW* | MSYS*) file=oopsdex_windows end=.exe ;;
  *) stop "there is no program for \"$(uname -s)\"." ;;
esac
case $(uname -m) in
  x86_64 | amd64) file=${file}_amd64$end ;;
  aarch64 | arm64) file=${file}_arm64$end ;;
  *) stop "there is no program for \"$(uname -m)\"." ;;
esac

if [ "$version" = latest ]; then
  address=$(curl -fsS --retry 3 -o /dev/null -w '%{redirect_url}' "$releases/latest") || stop "GitHub didn't say which version is the newest. Try it again."
  version=${address##*/}
fi
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
for name in "$file" checksums.txt; do
  curl -fsSL --retry 3 -o "$work/$name" "$releases/download/$version/$name" || stop "couldn't download $name of version $version."
done
# Never start a file that isn't exactly the one of the release.
want=$(awk -v file="$file" '$2 == file { print $1 }' "$work/checksums.txt")
if command -v sha256sum >/dev/null; then sum="sha256sum"; else sum="shasum -a 256"; fi
got=$($sum <"$work/$file" | cut -d' ' -f1)
if [ -z "$want" ] || [ "$got" != "$want" ]; then
  stop "the download of $file doesn't fit checksums.txt of version $version, so it wasn't started."
fi
chmod +x "$work/$file"

code=0
"$work/$file" check --json "$folder" >"$work/problems.json" 2>"$work/error" || code=$?
if [ "$code" -gt 1 ]; then
  message=$(cat "$work/error")
  stop "${message#Error: }"
fi

# Both need the name of a file from the main folder of the project.
main=$(pwd -P) here=$(cd "$folder" && pwd -P)
case $here in
  "$main") prefix= ;;
  "$main"/*) prefix=${here#"$main"/}/ ;;
  *) stop "the folder \"$folder\" isn't in this project." ;;
esac
count=$(json length "$work/problems.json")

# show_in_azure shows each problem on the page of the run, with its file and line.
show_in_azure() {
  local type=warning
  if [ "$fail" = true ]; then type=error; fi
  # https://learn.microsoft.com/en-us/azure/devops/pipelines/scripts/logging-commands
  json --arg type "$type" --arg prefix "$prefix" '
    def text: gsub("%"; "%AZP25") | gsub("\r"; "%0D") | gsub("\n"; "%0A") | gsub(";"; "%3B") | gsub("]"; "%5D");
    .[] | "##vso[task.logissue type=\($type);sourcepath=\($prefix + .file | text);linenumber=\(.line);code=\(.id | text)]"
      + ("Possible problem: \(.title). \(.risk)" | gsub("\\s+"; " ") | text)' "$work/problems.json"
}

# bitbucket <method> <address after the report> [<file>] sends something to Bitbucket. This proxy
# is a part of each pipeline, and logs in for it. So there is no password here, and it's "http".
bitbucket() {
  local address="http://api.bitbucket.org/2.0/repositories/$BITBUCKET_REPO_FULL_NAME/commit/$BITBUCKET_COMMIT/reports/oopsdex$2"
  if [ -n "${3:-}" ]; then
    set -- --request "$1" --header "Content-Type: application/json" --data-binary "@$3"
  else
    set -- --request "$1"
  fi
  curl -sS --fail-with-body --retry 3 --max-time 60 --proxy http://localhost:29418 "$@" "$address"
}

# show_in_bitbucket writes a report about this commit, which pull requests show with each problem at
# its line. A problem with that never stops the job.
show_in_bitbucket() {
  # Without "result", Bitbucket calls it neither failed nor passed.
  jq --arg version "$version" --arg fail "$fail" '{
    title: "Oopsdex", report_type: "SECURITY", reporter: "Oopsdex \($version)", link: "https://oopsdex.ultradevx.dev",
    details: (if length == 0 then "No known problems. That does not prove the project is secure: Oopsdex only finds the patterns in its handbook."
      else "These lines can be a security problem. If a line is fine, add a comment to it: oopsdex:ignore and the reason." end),
    data: [{title: "Possible problems", type: "NUMBER", value: length}]
  } + if length == 0 then {result: "PASSED"} elif $fail == "true" then {result: "FAILED"} else {} end' "$work/problems.json" >"$work/report.json"
  # A report can have 1,000 problems, and takes 100 at once. Each line of this file is one part.
  jq -c --arg prefix "$prefix" '
    def short($max): if length > $max then .[:$max - 1] + "…" else . end;
    [.[:1000] | to_entries[] | .key as $n | .value | {
      external_id: "oopsdex-\($n + 1)", annotation_type: "VULNERABILITY", severity: "HIGH",
      path: ($prefix + .file), line,
      summary: ("Possible problem: \(.title)" | gsub("\\s+"; " ") | short(450)),
      details: ("Risk: \(.risk)\n\nFix:\n\(.fix)" | short(2000))
    }] | range(0; length; 100) as $from | .[$from:$from + 100]' "$work/problems.json" >"$work/annotations"

  bitbucket DELETE "" >/dev/null 2>&1 || true # the one from an earlier run
  local part ok=true
  bitbucket PUT "" "$work/report.json" >"$work/answer" 2>&1 || ok=false
  while [ "$ok" = true ] && IFS= read -r part; do
    printf '%s' "$part" >"$work/part.json"
    bitbucket POST /annotations "$work/part.json" >"$work/answer" 2>&1 || ok=false
  done <"$work/annotations"
  if [ "$ok" = false ]; then
    echo "Couldn't write the report for Bitbucket, so the problems are only here. It said: $(head -c 300 "$work/answer")"
  fi
}

if [ "$system" = azure ]; then show_in_azure; else show_in_bitbucket; fi
printf 'Oopsdex %s checked the folder %s. Possible problems: %s\n' "$version" "$folder" "$count" | harmless
if [ "$count" = 0 ]; then
  echo "That doesn't prove the project is secure: Oopsdex only finds the patterns in its handbook."
  exit 0
fi
json --arg prefix "$prefix" '.[] | "\($prefix)\(.file):\(.line)  \(.title)" | gsub("[\r\n\u001b]+"; " ")' "$work/problems.json" | harmless
echo "To see the risk and the fix, run this on your computer: oopsdex check"
echo "If a line is fine, add a comment to it: oopsdex:ignore and the reason."
[ "$fail" = false ]
