---
title: __dirname doesn't exist in an ES module
match: 'ReferenceError: __(dirname|filename) is not defined in ES module scope'
example:
  - 'ReferenceError: __dirname is not defined in ES module scope'
links: https://nodejs.org/api/esm.html
---

## Cause
The file is an ES module: it ends in `.mjs`, or `package.json` has `"type": "module"`.
`__dirname` and `__filename` only exist in the older CommonJS modules.

## Fix
1. With Node.js 20.11 or newer, but not 21.0 and 21.1, use the values of the module:
   ```js
   import path from 'node:path';

   const file = path.join(import.meta.dirname, 'config.json');
   ```
   For `__filename`, it's `import.meta.filename`.
2. With an older Node.js, work them out from the address of the module:
   ```js
   import path from 'node:path';
   import { fileURLToPath } from 'node:url';

   const __filename = fileURLToPath(import.meta.url);
   const __dirname = path.dirname(__filename);
   ```
