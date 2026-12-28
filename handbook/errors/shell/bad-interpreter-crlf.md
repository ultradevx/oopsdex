---
title: The script has Windows line endings
match: '/(?:bin|usr)/[^\n:]*\^M: bad interpreter'
example: '/bin/bash^M: bad interpreter: No such file or directory'
links: https://git-scm.com/docs/gitattributes
---

## Cause
The script was saved with Windows line endings (CRLF). Linux and macOS read the invisible
`\r` as part of the program name, `/bin/bash^M`, which doesn't exist.

## Fix
1. Remove the `\r` characters: `sed -i 's/\r$//' deploy.sh`
   On macOS: `sed -i '' $'s/\r$//' deploy.sh`
2. In your editor, switch the line endings from CRLF to LF and save.
3. Keep it fixed in Git: add `*.sh text eol=lf` to `.gitattributes`.
