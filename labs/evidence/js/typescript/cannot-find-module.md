# TypeScript cannot resolve an imported module

Tested on 2026-12-30 with Node.js 26.15.1, npm 11.21.3, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.5, z3-solver 5.5.0, typescript 7.1.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
use_typescript
write shop/store/prices.ts <<'E'
export const shoes = 20;
E
write shop/app.ts <<'E'
import { shoes } from "./prices.ts";

console.log("Shoes cost", shoes);
E
````

## 2. Run the app
````sh
npx tsc
node shop/app.ts
````

It fails with the real error:
````text
shop/app.ts(1,23): error TS2307: Cannot find module './prices.ts' or its corresponding type declarations.
````

## 3. What Oopsdex says
````text
❌ TypeScript cannot resolve an imported module
   error TS2307: Cannot find module './prices.ts' or its corresponding type declarations.
````

## 4. Step 1 of the fix

> 1. For a relative import, check the path from the importing file and match the
>    filename's casing. For example, change `./shop` to `./store/shop` when the
>    file lives inside `store/`. Follow your runtime's extension rules.

````sh
sed -i 's#./prices.ts#./store/prices.ts#' shop/app.ts
````

Ran with Node.js 26.15.1, typescript 7.1.2.
The error is gone:
````text
Shoes cost 20
````
