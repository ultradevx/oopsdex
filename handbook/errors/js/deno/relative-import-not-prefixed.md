---
title: Deno doesn't know where to find this import
match:
  - 'Relative import path "[^"]+" not prefixed with '
  - 'Import "[^"]+" not a dependency'
example:
  - 'error: Relative import path "lodash" not prefixed with / or ./ or ../'
  - 'error: Import "lodash" not a dependency'
links:
  - https://docs.deno.com/runtime/fundamentals/modules/
  - https://docs.deno.com/runtime/reference/cli/add/
---

## Cause
The code imports a plain name like `lodash`, and `deno.json` doesn't say what it is.
Deno 2 has both messages: newer versions write `not a dependency`.

## Fix
1. If it's a package from npm, add it: `deno add npm:lodash`
   This writes it into the `imports` of `deno.json`. Your code can stay as it is.
2. A package from JSR, like the standard library: `deno add jsr:@std/path`
3. For a small script without `deno.json`, write it into the import:
   ```ts
   import _ from "npm:lodash@4";
   import { join } from "jsr:@std/path@1";
   ```
4. If it's your own file, start with `./`: `import { add } from "./utils.ts";`
5. If it's a part of Node.js, like `fs`, write `node:` in front:
   `import fs from "node:fs";`
