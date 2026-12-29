#!/usr/bin/env bash
# Looks for tasks that somebody took, but where nothing happened for a week. It asks the person
# once, and after another quiet week the task is free again. .github/workflows/quiet-tasks.yml
# starts it every day.
#   Every comment of a person starts the week again. Nobody is asked while they have an open pull
#   request here, and people of the team never.
# Usage: scripts/quiet.sh       needs GH_TOKEN and REPO
#        scripts/quiet.sh try   only prints what it would do
set -euo pipefail

week=$((7 * 24 * 3600))
now=${NOW:-$(date +%s)}
try=false
if [ "${1:-}" = try ]; then try=true; fi

# The name of Oopsie with the logo, because GitHub doesn't show the picture of the bot on a phone.
name=$(< "$(dirname "$0")/oopsie/name.md")
say() { gh api "repos/$REPO/issues/$1/comments" -f body="$name"$'\n\n'"$2" --silent; }

busy=$(gh api --paginate "repos/$REPO/pulls?state=open&per_page=100" -q '.[].user.login')
taken=$(gh api --paginate "repos/$REPO/issues?state=open&labels=help%20wanted&assignee=*&per_page=100" \
  -q '.[] | select(.pull_request | not) | .number as $n | .assignees[] | "\($n) \(.login)"')

while read -r issue person; do
  if [ -z "$issue" ] || grep -qxF "$person" <<< "$busy"; then continue; fi
  case $(gh api "repos/$REPO/collaborators/$person/permission" -q .permission || echo read) in
    admin | write) continue ;; # the team
  esac
  # When something happened the last time, and when we asked. Our question has this sign.
  sign="<!-- oopsie: quiet @$person -->"
  read -r last asked < <(gh api --paginate "repos/$REPO/issues/$issue/timeline?per_page=100" |
    jq -rs --arg person "$person" --arg sign "$sign" '
      add | [.[] | select(.event == "assigned" and .assignee.login == $person or .event == "commented" and .user.type == "User")
        | .created_at | fromdate] as $last
      | [.[] | select(.event == "commented" and .user.type == "Bot" and (.body // "" | contains($sign))) | .created_at | fromdate] as $asked
      | "\($last | max // 0) \($asked | max // 0)"')
  if [ "$last" = 0 ]; then continue; fi # GitHub didn't say when

  if [ "$asked" -gt "$last" ]; then
    if [ $((now - asked)) -lt "$week" ]; then continue; fi
    echo "#$issue: free again, @$person didn't answer"
    if [ "$try" = true ]; then continue; fi
    gh api -X DELETE "repos/$REPO/issues/$issue/assignees" -f "assignees[]=$person" --silent
    say "$issue" "This task is free again, so that somebody else can try it. Thank you for your interest, @$person! 💛 You can take it back any time with \`/take\`."
  elif [ $((now - last)) -ge "$week" ]; then
    echo "#$issue: ask @$person"
    if [ "$try" = true ]; then continue; fi
    say "$issue" "$sign
Hi @$person! 💛 How is it going with this task? It was quiet here for a week.

- **Still on it, or stuck?** Just write a short comment, and take the time you need. We like to help.
- **No time after all?** That's fine! Write \`/drop\`, and somebody else can do it.

Without an answer, it's free again in a week."
  fi
done <<< "$taken"
