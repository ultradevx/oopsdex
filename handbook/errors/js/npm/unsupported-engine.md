---
title: This npm package needs another version of Node.js
match: 'npm (warn|WARN|error|ERR!) (EBADENGINE|engine) Unsupported engine'
example:
  - 'npm warn EBADENGINE Unsupported engine {'
  - 'npm WARN EBADENGINE Unsupported engine {'
  - 'npm error engine Unsupported engine'
links:
  - https://docs.npmjs.com/cli/v12/configuring-npm/package-json#engines
  - https://nodejs.org/en/about/previous-releases
---

## Cause
A package says which versions of Node.js it works with, and yours isn't one of them. The
lines below show the name, the `required` version and your `current` one. If it's only a
warning, npm installs the package anyway, but it can fail later when you use it.

## Fix
1. Compare the two versions. `^20.19.0 || >=22.12.0` means: 20.19 or a newer 20, or
   22.12 and everything after it.
2. If yours is too old, install the LTS version from nodejs.org. With nvm on Linux and
   macOS: `nvm install --lts`
3. Open a new terminal, check with `node -v`, and install the packages again: `npm ci`
4. If you can't change Node.js, use an older version of the package. See what a version
   needs: `npm view <package>@<version> engines`
5. If it only happens in Docker or in CI, change the version there too, for example in
   `FROM node:<version>` or `node-version:`.

If npm stops with an error here, the project has `engine-strict=true` in `.npmrc`. Don't
remove it or use `--force`. The package still gets the wrong version of Node.js.
