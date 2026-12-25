---
title: TypeScript doesn't know this name
match: 'Cannot find name ''[^'']+'''
example:
  - 'src/app.test.ts(3,1): error TS2304: Cannot find name ''describe''.'
  - 'src/app.ts(22,1): error TS2552: Cannot find name ''usr''. Did you mean ''user''?'
links:
  - https://www.typescriptlang.org/tsconfig/#types
  - https://jestjs.io/docs/getting-started#type-definitions
---

## Cause
The name isn't defined in this file. It has a typo, its import is missing, or it comes
from a tool like Jest or Node.js and TypeScript doesn't have the types of this tool.

## Fix
1. Check the spelling. TypeScript often says "Did you mean" with the right name.
2. If it comes from a package or another file, import it:
   `import { useState } from "react"`
3. For `describe`, `it` and `expect`, import them from your test tool. For Vitest:
   `import { describe, it, expect } from "vitest"`
   For Jest, you can install the types instead: `npm install --save-dev @types/jest`
4. For `process`, `Buffer` and `require`: `npm install --save-dev @types/node`
5. If the types are installed and the error stays, name them in `tsconfig.json`.
   TypeScript 6 and newer don't load them on their own:
   ```json
   "compilerOptions": {
     "types": ["node", "jest"]
   }
   ```

Don't write `declare const describe: any`. TypeScript then stops checking how you
use it.
