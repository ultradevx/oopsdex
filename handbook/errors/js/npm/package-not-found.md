---
title: npm can't find a package with this name
match: 'npm (error|ERR!) 404 Not Found - GET http'
example:
  - 'npm error 404 Not Found - GET https://registry.npmjs.org/raect - Not found'
  - 'npm ERR! 404 Not Found - GET https://registry.npmjs.org/@acme%2fbuttons - Not found'
links:
  - https://docs.npmjs.com/cli/using-npm/scope
  - https://docs.npmjs.com/cli/commands/npm-login
---

## Cause
The registry (the server that npm downloads from) has no package with this name. The name
has a typo, or the package is private. For a private package, npm also says "404" when you
aren't logged in or have no access.

## Fix
1. Compare the name with the documentation of the package, and copy the install command
   from there. In the error, `%2f` means `/`.
2. If the name is in your `package.json`, correct it there too.
3. If the package is private, check who you are with `npm whoami`, and log in with
   `npm login`. If it still fails, ask the owner for access.
4. If your company has its own registry, `.npmrc` in the project must name it:
   `@acme:registry=https://npm.acme.example`

Don't just install a package with a similar name. Some are made to steal passwords and
keys, and they can run code as soon as you install them. If the name comes from an AI
tool, the package may never have existed, so check it on npmjs.com first.
