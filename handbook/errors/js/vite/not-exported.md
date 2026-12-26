---
title: Vite found no export with this name in the file
match: '"[^"]+" is not exported by "[^"]+"'
example:
  - 'src/App.jsx (2:7): "default" is not exported by "src/Button.jsx", imported by "src/App.jsx".'
  - '[MISSING_EXPORT] "default" is not exported by "src/Button.jsx".'
links:
  - https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Modules
  - https://rollupjs.org/troubleshooting/#error-name-is-not-exported-by-module
---

## Cause
An `import` asks for a name that the other file doesn't export. Often the two kinds are
mixed up: `"default"` means that you wrote the import without `{ }`, but the file has no
`export default`.

## Fix
1. Open the file after "exported by" and look at its `export`. Both must fit together:
   ```js
   export default function Button() {}   // import Button from "./Button"
   export function Button() {}           // import { Button } from "./Button"
   ```
2. If the kind is right, compare the name. Upper and lower case counts.
3. If the file has no `export` at all, add it.
4. In TypeScript, a type doesn't exist any more when Vite builds the app. If you pass one
   on, use the word `type`: `export type { User } from "./user"`
5. If the file is in `node_modules`, the package has probably removed or renamed this
   name in a new version. Look in its changelog.
6. If you have just renamed a file, check that no old file with the same name is left,
   like `Button.js` next to `Button.jsx`. Vite takes only one of them.
