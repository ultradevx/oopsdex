---
title: Git doesn't know where to push your new branch
match: 'fatal: The current branch \S+ has no upstream branch'
example: 'fatal: The current branch login has no upstream branch.'
links:
  - https://git-scm.com/docs/git-push
  - https://git-scm.com/docs/git-config
---

## Cause
The branch is new, and Git doesn't know yet which branch on the server belongs to it.

## Fix
1. Push it once with the server and the name. Later, `git push` alone is enough:
   `git push -u origin HEAD`
2. If you don't want to see this for any new branch, tell Git to set it up by itself
   (Git 2.37 or newer):
   `git config --global push.autoSetupRemote true`
