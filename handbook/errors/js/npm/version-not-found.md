---
title: npm can't find this version of the package
match: 'npm (error|ERR!) notarget No matching version found for'
example:
  - 'npm error notarget No matching version found for left-pad@^9.0.0.'
  - 'npm ERR! notarget No matching version found for left-pad@^9.0.0.'
links:
  - https://docs.npmjs.com/cli/commands/npm-view
  - https://docs.npmjs.com/cli/v12/using-npm/config#min-release-age
---

## Cause
The package exists, but not in this version. The number has a typo, the version was
removed, or your registry (the server that npm downloads from) doesn't have it yet.

## Fix
1. See which versions exist: `npm view left-pad versions`
2. Write one of them in `package.json`, or install the newest one:
   `npm install left-pad@latest`
3. If the version isn't in your `package.json`, another package asks for it. Update that
   package, or search for the name in `package-lock.json`.
4. If the version is on npmjs.com but not in your list, check the registry:
   `npm config get registry`
   A company registry can need some time, or somebody has to allow the new version.
5. If the message ends with "with a date before", npm is set to skip new versions. See the
   setting with `npm config get min-release-age` (in days).

Better wait for a few days than turn off `min-release-age`. It protects you from new
versions with bad code, which are often found and removed quickly.
