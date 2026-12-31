---
title: SvelteKit keeps server code out of the browser
match: 'Cannot import \S+ into (code that runs in the browser|client-side code)'
example:
  - 'Cannot import $lib/server/db.js into client-side code'
  - 'Cannot import $lib/server/db.js into code that runs in the browser, as this could leak sensitive information.'
  - 'Cannot import `#lib/server/db.js` into code that runs in the browser, as this could leak sensitive information.'
  - 'Cannot import $env/static/private into code that runs in the browser, as this could leak sensitive information.'
  - 'Cannot import src/routes/shop.server.js into code that runs in the browser, as this could leak sensitive information.'
links:
  - https://svelte.dev/docs/kit/server-only-modules
  - https://svelte.dev/docs/kit/load
---

## Cause
A page or component imports a file from `lib/server`, a file that ends in `.server.js` or
`.server.ts`, or the keys in `$env/static/private` (`$app/env/private` in SvelteKit 3).
It would be sent to every visitor, together with its passwords and keys.

## Fix
1. Get the data on the server, and give only the result to the page:
   ```js
   // src/routes/+page.server.js
   import { getProducts } from '$lib/server/db.js';

   export function load() {
     return { products: getProducts() };
   }
   ```
   The page reads it with `let { data } = $props();`. In SvelteKit 3, `$lib` is written
   `#lib`.
2. If the code has no secrets and the browser may see it, move it out of the server
   folder, for example to `src/lib/price.js`, and import it from there.
3. If you only need a type, use `import type`.
4. The message lists which file imports which. Follow that chain to find the first import
   that shouldn't be there.
