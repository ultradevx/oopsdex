---
title: It runs hidden code
match:
  - '\beval\s*\(\s*(atob|buffer\.from|require\()'
  - 'buffer\.from\(\s*[^)]{40,}(base64|hex)'
  - 'node\s+-e\s.*(child_process|\\x[0-9a-f]{2}\\x)'
  - 'base64\s+(-d|--decode)\b'
unsafe:
  - 'node -e "eval(atob(''Y29uc29sZS5sb2coMSk=''))"'
  - 'node -e "new Function(Buffer.from(''Y29uc29sZS5sb2coMSk7Y29uc29sZS5sb2coMik7'', ''base64'').toString())()"'
  - 'node -e "require(''child_process'').exec(''id'')"'
  - 'echo aWQ= | base64 -d > x.sh'
safe:
  - 'node -e "try { require(''./postinstall'') } catch (e) {}"'
  - 'node ./lib/install.js'
  - 'prebuild-install || node-gyp rebuild'
links:
  - https://attack.mitre.org/techniques/T1027/
  - https://docs.npmjs.com/cli/v11/using-npm/scripts
---

## Why it is suspicious
The script is written so that nobody can see what it does. A good package has no reason for that: its
code is open anyway.

## What to do
1. Look into the folder of the package in `node_modules`, or ask its makers, before you install it again.
2. If you don't trust it, remove it and delete `node_modules`. Install the others with
   `npm install --ignore-scripts`.
3. If it already ran, change the keys that this computer has: npm, GitHub, SSH and the ones in `.env`.
