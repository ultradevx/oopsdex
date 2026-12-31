#!/usr/bin/env bash
# The GitHub Action (see action.yml): downloads Oopsdex, runs "oopsdex check" and shows each
# problem at its line. It runs on Linux, macOS (with Bash 3.2) and Windows (with Git Bash).
set -euo pipefail

releases=https://github.com/ultradevx/oopsdex/releases
folder=${FOLDER:-.}
fail=${FAIL:-true}
comment=${COMMENT:-false}
exclude=${EXCLUDE:-}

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
case $comment in true | false) ;; *) stop "\"comment\" can be true or false, and not \"$comment\"." ;; esac
case $folder in -*) folder=./$folder ;; esac # not an option of a command
[ -d "$folder" ] || stop "There is no folder called \"$folder\". Is actions/checkout before this step?"
command -v jq >/dev/null || stop "This needs jq. The runners of GitHub have it, so please install it on yours: https://jqlang.org"

# One pattern per line of "exclude". Empty lines are skipped. Bash 3.2 (macOS) fails on an empty
# array with set -u, hence the form ${excludes[@]+...} below.
excludes=()
while IFS= read -r pattern; do
  pattern=${pattern%$'\r'}
  [ -n "$pattern" ] || continue
  excludes+=("--exclude=$pattern")
done <<<"$exclude"

# write_comment writes the file $1 as a comment on the pull request, or changes the comment from
# an earlier push. If "new" isn't $2, it only changes one. A problem with that never stops the
# job: in a pull request from a fork, for example, the token can only read.
write_comment() {
  local pull ids error=$work/comment-error
  pull=$(json '.pull_request.number // empty' "${GITHUB_EVENT_PATH:-/dev/null}" 2>/dev/null) || pull=
  if [ -z "$pull" ]; then
    echo "\"comment\" is only for pull requests, so there is no comment for this run."
    return
  fi
  if ! command -v gh >/dev/null; then
    echo "::notice title=Oopsdex::The comment on the pull request needs gh. The runners of GitHub have it, so please install it on yours: https://cli.github.com"
    return
  fi
  # Only a comment of our own: somebody else could write one with the same mark.
  # shellcheck disable=SC2016 # the $ belong to GraphQL
  if ids=$(gh api graphql --paginate -F owner="${GITHUB_REPOSITORY%%/*}" -F name="${GITHUB_REPOSITORY#*/}" -F pull="$pull" -f query='
      query($owner: String!, $name: String!, $pull: Int!, $endCursor: String) {
        repository(owner: $owner, name: $name) { pullRequest(number: $pull) {
          comments(first: 100, after: $endCursor) {
            pageInfo { hasNextPage endCursor }
            nodes { databaseId viewerDidAuthor body }
          }
        } }
      }' 2>"$error" >"$work/comments.json" &&
      json --arg mark "$mark" '.data.repository.pullRequest.comments.nodes[]
        | select(.viewerDidAuthor and (.body | startswith($mark))) | .databaseId' "$work/comments.json"); then
    ids=${ids%%$'\n'*}
    if [ -n "$ids" ]; then
      gh api --method PATCH "repos/$GITHUB_REPOSITORY/issues/comments/$ids" -F body=@"$1" >/dev/null 2>"$error" && return
    elif [ "$2" = new ]; then
      gh api --method POST "repos/$GITHUB_REPOSITORY/issues/$pull/comments" -F body=@"$1" >/dev/null 2>"$error" && return
    else
      return 0 # there is nothing to say yet
    fi
  fi
  echo "::notice title=Oopsdex::$(escape "Couldn't write the comment on the pull request. In one from a fork, that is normal. Otherwise, the job needs this permission: pull-requests: write. GitHub said: $(head -c 300 "$error")")"
}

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
"$work/$file" check --json ${excludes[@]+"${excludes[@]}"} "$folder" >"$work/problems.json" 2>"$work/error" || code=$?
if [ "$code" -gt 1 ]; then
  message=$(cat "$work/error")
  stop "${message#Error: }"
fi
count=$(json length "$work/problems.json")
echo "Oopsdex $version checked the folder $(printf '%q' "$folder"). Possible problems: $count"
# Two folders of one project can have a comment each.
mark="<!-- oopsdex $(printf '%s' "$folder" | $sum | cut -c1-12) -->"
if [ "$count" = 0 ]; then
  if [ "$comment" = true ]; then
    printf '%s\n' "$mark" "### Oopsdex finds no known problems anymore" "" \
      "That doesn't prove the project is secure: Oopsdex only finds the patterns in its handbook." >"$work/comment.md"
    write_comment "$work/comment.md" change
  fi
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

if [ "$comment" = true ]; then
  # In <pre>, GitHub reads the name of a file as text, and never as Markdown or as @somebody. The
  # texts about the risk and the fix come from the handbook. A comment has at most 65,536 letters.
  json --arg mark "$mark" --arg prefix "$prefix" --arg count "$count" \
    --arg code "${GITHUB_SERVER_URL:-https://github.com}/$GITHUB_REPOSITORY/blob/${GITHUB_SHA:-HEAD}/" \
    --arg run "${GITHUB_SERVER_URL:-https://github.com}/$GITHUB_REPOSITORY/actions/runs/${GITHUB_RUN_ID:-}" '
    def line: gsub("[\r\n]+"; " ") | @html;
    [$mark, "### Oopsdex found possible problems: \($count)", "<pre>"]
    + [.[:50][] | ($prefix + .file) as $file
       | "\($file):\(.line)" as $place
       | (if $file | startswith("/") then $place | line
          else "<a href=\"\($code)\($file | split("/") | map(@uri) | join("/"))#L\(.line)\">\($place | line)</a>" end)
         + "  \(.title | line)"]
    + ["</pre>", ""]
    + (if length > 50 then ["The [summary of the run](\($run)) has the other \(length - 50).", ""] else [] end)
    + (unique_by(.id)[:12] | map("<details><summary>\(.title | line)</summary>", "", "**Risk:** \(.risk)", "", "**Fix:**", "", .fix, "", "</details>"))
    + ["", "If a line is fine, add a comment to it: `oopsdex:ignore` and the reason. This comment changes with each push."]
    | join("\n")' "$work/problems.json" >"$work/comment.md"
  write_comment "$work/comment.md" new
fi

[ "$fail" = false ]
