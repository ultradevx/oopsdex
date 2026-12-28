---
title: Bash reached the end of the script too early
match: 'syntax error: unexpected end of file'
example: 'deploy.sh: line 12: syntax error: unexpected end of file'
links: https://www.gnu.org/software/bash/manual/bash.html
---

## Cause
Something is opened and never closed: an `if` without `fi`, a loop without `done`, a
`case` without `esac`, a `{`, or a quote. Windows line endings can cause it too.

## Fix
1. Check that every `if`, `for`, `while`, `case` and `{` has its closing word.
2. Look for a quote that is never closed.
3. Check the syntax without running it: `bash -n deploy.sh`
4. Remove Windows line endings: `sed -i 's/\r$//' deploy.sh`
