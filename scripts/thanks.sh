#!/usr/bin/env bash
# Thanks somebody from outside of the team for a merged pull request, and shows a free task that is
# like the one they did. .github/workflows/thanks.yml starts it after each merge.
# Usage: scripts/thanks.sh       needs GH_TOKEN, REPO, NUMBER and PERSON
#        scripts/thanks.sh try   only prints the comment
set -euo pipefail

here=$(dirname "$0")

# All merged pull requests from outside of the team: one line with the person for each. This one
# is so new that GitHub may not list it yet.
merged=$(gh api --paginate "repos/$REPO/pulls?state=closed&per_page=100" -q '.[]
  | select(.merged_at and .user.type == "User" and (.author_association | IN("OWNER", "MEMBER", "COLLABORATOR") | not))
  | "\(.number) \(.user.login)"')
merged=$(printf '%s\n' "$merged" "$NUMBER $PERSON" | sort -u | cut -d' ' -f2)
theirs=$(grep -cxF "$PERSON" <<< "$merged" || true)
people=$(sort -u <<< "$merged" | grep -c . || true)

if [ "$theirs" -le 1 ]; then
  text="Your first pull request here is merged, @$PERSON! 🎉 You are **contributor number $people** from outside of our team. Thank you, that means a lot to us. 💛"
else
  text="Merged! 🎉 This is your pull request number **$theirs** here, @$PERSON. Thank you for coming back! 💛"
fi

# The task that this closed: "Closes #12" in the description.
body=$(gh api "repos/$REPO/pulls/$NUMBER" -q '.body // ""')
closed=$(grep -ioE '(close[sd]?|fix(e[sd])?|resolve[sd]?):? +#[0-9]+' <<< "$body" | grep -oE '[0-9]+' | head -n 1) || true
done='{}'
if [ -n "$closed" ]; then
  done=$(gh api "repos/$REPO/issues/$closed" 2> /dev/null) || done='{}'
fi

# Somebody who still has a task doesn't need another one. Otherwise, a task with the same labels
# and about the same tool, like "(Kubernetes)". The big ones are only for people who look for them.
has=$(gh api "repos/$REPO/issues?assignee=$PERSON&state=open&per_page=100" -q '[.[] | select(.pull_request | not)] | length')
if [ "$has" = 0 ]; then
  next=$(gh api --paginate "repos/$REPO/issues?state=open&labels=help%20wanted&assignee=none&per_page=100" |
    jq -rs --argjson done "$done" --argjson number "$NUMBER" '
      def tool: (.title // "") | [scan("\\(([^()]+)\\)$")] | first // [] | first // "";
      ($done | [.labels[]?.name]) as $labels | ($done | tool) as $tool
      | add | map(select((.pull_request | not) and (.title | test("^(Big|Expert) task") | not) and .number != $done.number)
        | {number, points: (([.labels[].name] - ([.labels[].name] - $labels) | length) + if $tool != "" and tool == $tool then 5 else 0 end)})
      | (map(.points) | max) as $most | map(select(.points == $most)) | sort_by(.number)
      | if length == 0 then empty else .[$number % length].number end')
  if [ -n "$next" ]; then
    text+=$'\n\n'"Would you like to do another one? This task is free, and similar to yours:"$'\n\n'"- #$next"$'\n\n'"Write \`/take\` there, and it's yours. Or [choose another one](https://oopsdex.ultradevx.dev/contribute/)."
  fi
fi

comment="<!-- oopsie: thanks -->
$(< "$here/oopsie/name.md")

$text"
if [ "${1:-}" = try ]; then
  echo "$comment"
  exit
fi
file=$(mktemp)
trap 'rm -f "$file"' EXIT
echo "$comment" > "$file"
"$here/comment.sh" "$NUMBER" "$file"
