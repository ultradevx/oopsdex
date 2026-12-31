---
title: The build no longer stops when the linter finds a mistake
old: Next.js 15
new: Next.js 16
hits:
  - an updated app
  - an updated app with the new config files
  - a new app
files: 'package.json'
match: '"build"\s*:\s*"[^"]*\bnext build'
except: 'lint|biome'
unsafe: '"build": "next build",'
safe:
  - '"build": "eslint . && next build",'
  - '"dev": "next dev",'
links:
  - https://nextjs.org/docs/app/guides/upgrading/version-16#next-lint-command
  - https://nextjs.org/docs/app/api-reference/config/eslint
---

## What happens
In Next.js 15, `next build` also started ESLint. If it found a mistake, the build stopped, and the
mistake didn't go online. Next.js 16 doesn't start ESLint anymore, so the build passes. If you have no
other step for the linter, for example in GitHub Actions, nobody checks the code now.

The old command `next lint` is gone too, but there you get an error. An app without ESLint is not hit.

## Example
```json
"scripts": {
  "build": "next build"
}
```

## Fix
1. Start ESLint before the build, in `package.json`:

   ```json
   "build": "eslint . && next build"
   ```

## Why it changed
Not everybody uses ESLint. Now each project decides which linter it uses, and when.
