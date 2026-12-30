---
title: Node.js can't find a package or file
match:
  - 'Error: Cannot find module ''(?:[^.]|\.\.?/)'
  - 'ERR_MODULE_NOT_FOUND'
example:
  - 'Error: Cannot find module ''express'''
  - 'Error [ERR_MODULE_NOT_FOUND]: Cannot find package ''express'' imported from /app/index.mjs'
---

## Cause
The code imports something that isn't there. A plain name like `express` is a
package that isn't installed. A path like `./utils` is a file that doesn't
exist at that place.

## Fix
1. For a package, install what the project needs: `npm install`
2. If it still isn't found, it isn't in `package.json`: `npm install express`
3. For a file, check the path and the upper and lower case. Linux cares about case, so
   `./Utils` can work on your computer and fail on the server.
4. In ES modules, write the file ending: `import x from './utils.js'`
5. If the path is in `dist` or `build`, build the project first.
