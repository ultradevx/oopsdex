---
title: The script uses a variable that is not set
match: '(?:line \d+|bash): [A-Za-z_$0-9]+: unbound variable'
example: 'deploy.sh: line 3: API_URL: unbound variable'
links: https://www.gnu.org/software/bash/manual/bash.html
---

## Cause
The script has `set -u` (or `set -euo pipefail`), so reading a variable that was never set
stops it. The name may have a typo, or the variable or argument wasn't passed in.

## Fix
1. Check the spelling of the name in the message.
2. Set it when you run the script: `API_URL=https://example.com ./deploy.sh`
3. Give a default value: `${API_URL:-http://localhost}`
4. For arguments such as `$1`, check how many were given first:
   `if [ $# -lt 1 ]; then echo "usage"; exit 1; fi`
