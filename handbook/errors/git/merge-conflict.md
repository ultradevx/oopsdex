---
title: Git stopped because two branches changed the same lines
match: 'Automatic merge failed; fix conflicts and then commit the result'
example: 'Automatic merge failed; fix conflicts and then commit the result.'
links: https://git-scm.com/docs/git-merge#_how_conflicts_are_presented
---

## Cause
Two branches changed the same lines of a file, and Git can't tell which version to keep.
Nothing is lost; Git paused the merge so you can choose.

## Fix
1. See which files have conflicts under `both modified`: `git status`
2. Open each file. Your lines are between `<<<<<<<` and `=======`, and the other branch
   is between `=======` and `>>>>>>>`. Keep what you want and delete all three markers.
3. Mark each resolved file and finish the merge:
   `git add <file>` and then `git commit`
4. To cancel the merge and go back to how things were before: `git merge --abort`
