#!/usr/bin/env bash
# Gives a task to the person who asks for it in a comment, or takes it back.
# .github/workflows/take.yml starts it for every comment on a task, with the comment in COMMENT.
#   /take, or words like "I'd like to work on this": the person gets the task.
#   /drop: the task is free again.
# Usage: scripts/take.sh        needs GH_TOKEN, REPO, ISSUE, PERSON, KNOWN and COMMENT
#        scripts/take.sh what   only says what the comment asks for: take, ask, drop or nothing
set -euo pipefail

most=3 # open tasks of one person, so that nobody reserves many

# wants says what a comment asks for. Quoted text, from an answer to somebody, doesn't count.
wants() {
  local text
  text=$(grep -v '^[[:space:]]*>' <<< "$1" | tr '\r\n\t' '   ' | sed "s/’/'/g" | tr '[:upper:]' '[:lower:]') || true
  if grep -qE '(^| )/drop( |$)' <<< "$text"; then
    echo drop
  elif grep -qE '(^| )/take( |$)' <<< "$text"; then
    echo take
  elif grep -qE "(assign|give) (it|this|this one|this issue|this task) to me|assign me" <<< "$text"; then
    echo ask
  # No sentence end in between, so "I'd like to know more. Does this work?" doesn't count.
  elif grep -qE "(^|[^a-z])(i'd (like|love) to|i would (like|love) to|i want to|i wanna|i'll|i will|i can|can i|could i|may i|let me) ([a-z]+ ){0,2}(take|work on|do|try|pick up|tackle|claim|fix|solve|add) (it|this|that)([^a-z]|$)" <<< "$text"; then
    echo ask
  else
    echo nothing
  fi
}

want=$(wants "$COMMENT")
if [ "${1:-}" = what ]; then
  echo "$want"
  exit
fi
[ "$want" = nothing ] && exit

# The name of Oopsie with the logo, because GitHub doesn't show the picture of the bot on a phone.
name=$(< "$(dirname "$0")/oopsie/name.md")
say() { gh api "repos/$REPO/issues/$ISSUE/comments" -f body="$name"$'\n\n'"$1" --silent; }

issue=$(gh api "repos/$REPO/issues/$ISSUE")
has=$(jq -r '[.assignees[].login] | join(" ")' <<< "$issue")

if [ "$want" = drop ]; then
  if [[ " $has " == *" $PERSON "* ]]; then
    gh api -X DELETE "repos/$REPO/issues/$ISSUE/assignees" -f "assignees[]=$PERSON" --silent
    say "Thanks for telling us, @$PERSON! 💛 The task is free again."
  fi
  exit
fi

if [ -n "$has" ]; then
  # Only an answer to /take: other words can be part of a talk with the person who has it.
  if [ "$want" = take ] && [[ " $has " != *" $PERSON "* ]]; then
    say "Thank you, @$PERSON! 💛 Somebody is already working on this one. [Here are the tasks that are free](https://oopsdex.ultradevx.dev/contribute/)."
  fi
  exit
fi

# A translation is for somebody new who speaks the language.
if jq -e '.labels | any(.name == "translation")' <<< "$issue" > /dev/null; then
  case $KNOWN in
    OWNER | MEMBER | COLLABORATOR)
      say "We keep this one for somebody new who speaks the language, @$PERSON! 💛 [Here are the other tasks](https://oopsdex.ultradevx.dev/contribute/)."
      exit
      ;;
  esac
fi

open=$(gh api "repos/$REPO/issues?assignee=$PERSON&state=open&per_page=100" -q '[.[] | select(.pull_request | not)] | length')
if [ "$open" -ge "$most" ]; then
  say "Thank you, @$PERSON! 💛 You have $open open tasks already, so please finish one of them first."
  exit
fi

gh api "repos/$REPO/issues/$ISSUE/assignees" -f "assignees[]=$PERSON" --silent
guide="[Setup for working on the code](https://github.com/$REPO/blob/main/CONTRIBUTING.md#setup-for-working-on-the-code) gets you started."
if jq -e '.labels | any(.name == "new error")' <<< "$issue" > /dev/null; then
  guide="[Adding an error](https://github.com/$REPO/blob/main/CONTRIBUTING.md#adding-an-error) has all the steps."
fi
if jq -e '.labels | any(.name == "translation")' <<< "$issue" > /dev/null; then
  guide="[Translating the website](https://github.com/$REPO/blob/main/CONTRIBUTING.md#translating-the-website) has all the steps."
fi
hello="It's yours, @$PERSON!"
case $KNOWN in
  NONE | FIRST_TIMER | FIRST_TIME_CONTRIBUTOR) hello="Welcome, @$PERSON! It's yours." ;;
esac
say "$hello 💛 $guide Questions are welcome here or on [Discord](https://discord.gg/KgAMnmDbje).

No time after all? Write \`/drop\`, and somebody else can do it."
