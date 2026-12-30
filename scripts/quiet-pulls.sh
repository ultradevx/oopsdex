#!/usr/bin/env bash
# Reminds people of our review, when we asked for a change and nothing happened for a week. It asks
# once for each review, and never closes a pull request. .github/workflows/quiet-tasks.yml starts it
# every day. People of the team are never asked.
# Usage: scripts/quiet-pulls.sh       needs GH_TOKEN and REPO
#        scripts/quiet-pulls.sh try   only prints what it would do
set -euo pipefail

week=$((7 * 24 * 3600))
now=${NOW:-$(date +%s)}
sign="<!-- oopsie: quiet pull request -->"

pulls=$(gh api --paginate "repos/$REPO/pulls?state=open&per_page=100" -q '.[]
  | select((.draft | not) and .user.type == "User" and (.author_association | IN("OWNER", "MEMBER", "COLLABORATOR") | not))
  | "\(.number) \(.user.login)"')

while read -r number person; do
  if [ -z "$number" ]; then continue; fi
  # Our last review, and the last thing that happened after it. A merge of main into the branch
  # doesn't count: we often do that ourselves.
  wait=$(gh api --paginate "repos/$REPO/issues/$number/timeline?per_page=100" |
    jq -rs --arg person "$person" --arg sign "$sign" '
      add
      | (map(.event == "reviewed" and .state == "changes_requested"
          and (.author_association | IN("OWNER", "MEMBER", "COLLABORATOR"))) | rindex(true)) as $review
      | if $review == null then empty else
          .[$review].submitted_at as $at | .[$review + 1:]
          | if any(.event == "committed" and (.parents | length) < 2
                or .event == "head_ref_force_pushed"
                or .event == "reviewed" and .state == "approved"
                or .event == "commented" and .user.type == "Bot" and (.body // "" | contains($sign))
                or (.event == "commented" or .event == "reviewed") and .user.login == $person)
            then empty
            else [$at, (.[] | select(.event == "commented" and .user.type == "User") | .created_at)] | map(fromdate) | max
            end
        end')
  if [ -z "$wait" ] || [ $((now - wait)) -lt "$week" ]; then continue; fi
  echo "#$number: ask @$person"
  if [ "${1:-}" = try ]; then continue; fi
  gh api "repos/$REPO/issues/$number/comments" --silent -f body="$(< "$(dirname "$0")/oopsie/name.md")

$sign
Hi @$person! 💛 Your pull request is almost there: only the change from our review is missing.

- **Do you need help, or is something not clear?** Just ask here.
- **No time right now?** That's fine. Tell us, and we can finish it together. It stays your work.

Take the time you need. I only ask once."
done <<< "$pulls"
