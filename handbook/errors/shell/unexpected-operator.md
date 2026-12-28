---
title: The shell does not know == inside [ ]
match: '\[: [^\n]{0,80}unexpected operator'
example: 'sh: 1: [: ==: unexpected operator'
links: https://pubs.opengroup.org/onlinepubs/9699919799/utilities/test.html
---

## Cause
`==` works in bash, but the script is run by `sh`, which only knows `=`. An empty variable
without quotes can cause the same message.

## Fix
1. Use one `=` and quote the variable: `[ "$name" = "admin" ]`
2. Or run the script with bash: `bash deploy.sh`
3. Or put `#!/bin/bash` on the first line and run it as `./deploy.sh`, not `sh deploy.sh`.
