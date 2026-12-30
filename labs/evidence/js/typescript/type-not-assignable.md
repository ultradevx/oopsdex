# TypeScript expected another type for this value

Tested on 2026-12-30 with Node.js 26.15.1, npm 11.21.3, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.5, z3-solver 5.5.0, typescript 7.1.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
use_typescript
write shop/app.ts <<'E'
const count: number = process.argv[2];

console.log("Order", count, "shoes for", count * 20);
E
````

## 2. Run the app
````sh
npx tsc
node shop/app.ts 3
````

It fails with the real error:
````text
shop/app.ts(1,7): error TS2322: Type 'string' is not assignable to type 'number'.
````

## 3. What Oopsdex says
````text
❌ TypeScript expected another type for this value
   TS2322: Type 'string' is not assignable to type 'number'.
````

## 4. Step 2 of the fix

> 2. If the value has the wrong type, convert it: `const count: number = Number(input)`.
>    Text that isn't a number becomes `NaN`, so check with `Number.isNaN(count)`.

````sh
sed -i 's/process.argv\[2\]/Number(process.argv[2])/' shop/app.ts
````

Ran with Node.js 26.15.1, typescript 7.1.2.
The error is gone:
````text
Order 3 shoes for 60
````
