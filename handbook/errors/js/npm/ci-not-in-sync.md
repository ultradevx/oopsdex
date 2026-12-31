---
title: package.json and package-lock.json don't match
match: 'can only install packages when your package\.json and package-lock\.json.* are in sync'
example:
  - 'npm error `npm ci` can only install packages when your package.json and package-lock.json or npm-shrinkwrap.json are in sync.'
  - 'npm error `npm ci` can only install packages when your package.json and package-lock.json are in sync.'
links: https://docs.npmjs.com/cli/commands/npm-ci
---

## Cause
Someone changed `package.json` without updating `package-lock.json`. `npm ci` refuses to
install because it only installs the exact versions recorded in the lock file.

## Fix
1. Run `npm install` locally to update `package-lock.json`, then commit both files.
2. Don't replace `npm ci` with `npm install` in CI or Dockerfiles. That can install
   different dependency versions than the ones you tested.
