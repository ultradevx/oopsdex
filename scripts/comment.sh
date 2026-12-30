#!/usr/bin/env bash
# Writes a comment of Oopsie, or updates the one with the same sign: the first line of the file.
# So a pull request never gets the same comment twice.
# Usage: scripts/comment.sh <number> <file>             needs GH_TOKEN and REPO
#        scripts/comment.sh <number> <file> update      only if there is a comment already
set -euo pipefail

number=$1 file=$2 mode=${3:-}
[[ $number =~ ^[0-9]+$ ]] || { echo "Error: '$number' isn't a number" >&2; exit 2; }
sign=$(head -n 1 "$file")
[[ $sign == '<!-- oopsie: '*' -->' ]] || { echo "Error: $file doesn't start with a sign" >&2; exit 2; }

old=$(gh api --paginate "repos/$REPO/issues/$number/comments?per_page=100" |
  jq -rs --arg sign "$sign" 'add | [.[] | select(.user.type == "Bot" and (.body | startswith($sign)))] | last | .id // empty')
if [ -n "$old" ]; then
  # Another app can't change it: it's from the time before Oopsie had its own name.
  if gh api -X PATCH "repos/$REPO/issues/comments/$old" -F "body=@$file" --silent; then exit; fi
fi
if [ -z "$old" ] && [ "$mode" = update ]; then exit; fi
gh api "repos/$REPO/issues/$number/comments" -F "body=@$file" --silent
