#!/usr/bin/env bash
# Posts news in our Discord server. Used by discord.yml, new-tasks.yml and release.yml in
# .github/workflows. Everything else that Oopsie posts is in internal/discord.
#
#   scripts/discord.sh release v0.3.0         a new release, in #announcements
#   scripts/discord.sh task                   an open beginner task, in #general
#   scripts/discord.sh tasks <run>            the beginner tasks that are new since the last
#                                             run of new-tasks.yml, in #general. It mentions
#                                             the role in DISCORD_TASKS
#   scripts/discord.sh test                   a short message in each channel
#
# Each channel has a webhook. Its address is a secret, because everybody who knows it
# can post there: DISCORD_ANNOUNCEMENTS, DISCORD_GENERAL, DISCORD_ERRORS,
# DISCORD_SECURITY, DISCORD_GITHUB and DISCORD_VERSIONS. Without one, nothing is posted there.
# DRY_RUN=1 prints the messages instead.
set -euo pipefail

repo=${GITHUB_REPOSITORY:-ultradevx/oopsdex}
url=https://github.com/$repo
all_tasks="$url/issues?q=is%3Aopen+label%3A%22good+first+issue%22"

# In each channel, Oopsie has another job, with its own name and picture (docs/oopsie).
# Oopsie Builder is in #github-updates, where GitHub itself posts too.
declare -A jobs=([ANNOUNCEMENTS]=News [GENERAL]=Buddy [ERRORS]=Fixer [SECURITY]=Cyber [GITHUB]=Builder [VERSIONS]=Alert)

# post <channel> <text> [everyone | number of a role] posts as the Oopsie of that channel.
# Names and titles come from other people, so they can't mention anybody
# (allowed_mentions). Only use "everyone" for text that is all ours. With a role, only that
# one can be mentioned.
# Flag 4 hides the link previews.
post() {
  local secret=DISCORD_$1 job=${jobs[$1]} body
  local webhook=${!secret:-}
  body=$(jq -n --arg text "$2" --arg mention "${3:-}" \
    --arg avatar "https://raw.githubusercontent.com/$repo/main/docs/oopsie/${job,,}.png" --arg name "Oopsie $job" '{
    username: $name, avatar_url: $avatar, content: $text[:2000], flags: 4, 
    allowed_mentions: (if $mention | test("^[0-9]+$") then {parse: [], roles: [$mention]}
      else {parse: [$mention | select(. != "")]} end)
  }')
  if [ -n "${DRY_RUN:-}" ]; then
    echo "$1 $body"
    return
  fi
  webhook=$(tr -d '[:space:]' <<<"$webhook")
  if [ -z "$webhook" ]; then
    echo "::notice::The secret $secret is not set, so nothing was posted there."
    return
  fi
  if ! [[ $webhook =~ ^https://(discord|discordapp)\.com/api/webhooks/[0-9]+/[A-Za-z0-9_-]+$ ]]; then
    echo "::error::The secret $secret is not the address of a Discord webhook."
    return 1
  fi
  if ! curl --silent --show-error --fail --retry 3 --max-time 20 --output /dev/null \
    --header 'Content-Type: application/json' --data-binary @- "$webhook" <<<"$body"; then
    echo "::error::Discord didn't accept the message for $secret. Does the webhook still exist?"
    return 1
  fi
  echo "Posted with $secret."
}

# plain makes text from other people safe to show: one line, without formatting.
# Round brackets stay as they are: Discord shows the \ in front of them inside a link.
plain() { tr -s '[:cntrl:]' ' ' <<<"$1" | sed 's/[][\\*_~`|<>#]/\\&/g; s/ *$//'; }

release() {
  post ANNOUNCEMENTS "@everyone **Oopsdex $1 is out** 🎉

What is new, and the download for Windows, macOS and Linux: $url/releases/tag/$1" everyone
}

# task picks one beginner task that nobody works on yet.
task() {
  local issue
  # Everybody can open an issue, so only the ones of the team count.
  issue=$(gh api "repos/$repo/issues?labels=good%20first%20issue&state=open&assignee=none&per_page=100" \
    --jq '.[] | select(.pull_request | not) | select(.author_association | IN("OWNER", "MEMBER", "COLLABORATOR"))
      | "\(.number) \(.title)"' | shuf -n 1)
  if [ -z "$issue" ]; then
    echo "::notice::There is no open beginner task."
    return
  fi
  post GENERAL "**Beginner task of the week** 🛠️

[$(plain "${issue#* }")]($url/issues/${issue%% *})

It's one small text file, and you don't need Go for it. Want it? Write a comment on the task, and ask in this channel if you get stuck. Here are all tasks: $all_tasks"
}

# tasks lists the new beginner tasks. <run> is the number of this run of new-tasks.yml. It
# looks from the start of the last run that worked to the start of this one, so each task
# comes exactly once, also if Discord wasn't reachable in between.
tasks() {
  local since until new count list role=${DISCORD_TASKS:-}
  until=$(gh api "repos/$repo/actions/runs/$1" --jq .created_at)
  since=$(gh api "repos/$repo/actions/workflows/new-tasks.yml/runs?status=success&per_page=1" \
    --jq '.workflow_runs[0].created_at // empty')
  if [ -z "$since" ]; then since=$(date -u -d "$until - 1 hour" +%Y-%m-%dT%H:%M:%SZ); fi
  # Everybody can open an issue, so only the ones of the team count.
  new=$(gh api "repos/$repo/issues?labels=good%20first%20issue&state=open&sort=created&per_page=100" |
    jq --arg since "$since" --arg until "$until" '[.[]
      | select(.pull_request | not) | select(.created_at > $since and .created_at <= $until)
      | select(.author_association | IN("OWNER", "MEMBER", "COLLABORATOR"))
      | {number, title: .title[:100]}]')
  count=$(jq length <<<"$new")
  if [ "$count" -eq 0 ]; then
    echo "::notice::There are no new beginner tasks."
    return
  fi
  list=$(list_tasks "$new")
  if [ "$count" -gt 8 ]; then list+="
• … and $((count - 8)) more"; fi
  local headline="$count new beginner tasks" ask="Want one? Write a comment on it"
  if [ "$count" -eq 1 ]; then headline="A new beginner task" ask="Want it? Write a comment on the task"; fi
  local text="**$headline** 🛠️

$list

$ask, and ask in this channel if you get stuck. Here are all tasks: $all_tasks"
  if [[ $role =~ ^[0-9]+$ ]]; then
    text+="
-# <@&$role>"
  else
    role=''
  fi
  post GENERAL "$text" "$role"
}

# list_tasks shows up to 8 of the tasks. If there are more, it takes some from the start, the
# middle and the end, because similar ones are usually opened one after the other.
list_tasks() {
  local number title kind
  jq -r 'sort_by(.number) as $all | ($all | length) as $n | [$n, 8] | min as $show
    | range($show) | $all[. * $n / $show | floor] | "\(.number) \(.title)"' <<<"$1" |
    while read -r number title; do
      kind=''
      case $title in
        'Add error: '*) kind='**Error:** ' title=${title#*: } ;;
        'Add security check: '*) kind='**Security:** ' title=${title#*: } ;;
        'Add service: '*) kind='**Service:** ' title=${title#*: } ;;
      esac
      echo "• $kind[$(plain "$title")]($url/issues/$number)"
    done
}

test_channels() {
  local channel failed=0
  for channel in ANNOUNCEMENTS GENERAL ERRORS SECURITY GITHUB VERSIONS; do
    post "$channel" "Hi, I'm Oopsie ${jobs[$channel]}! 👋 This is a test. From now on, I post news here." || failed=1
  done
  return "$failed"
}

case ${1:-} in
  release) release "$2" ;;
  task) task ;;
  tasks) tasks "$2" ;;
  test) test_channels ;;
  *) sed -n '2,/^set/p' "$0" | sed '$d; s/^# \{0,1\}//' && exit 1 ;;
esac
