# TypeScript found no form of the function that fits

Tested on 2026-12-30 with Node.js 26.15.1, npm 11.21.3, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.5, z3-solver 5.5.0, typescript 7.1.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
use_typescript
write shop/app.ts <<'E'
interface Order { product: string; day?: string }

const order: Order = { product: "Shoes" };
console.log(order.product, new Date(order.day).getFullYear());
E
````

## 2. Run the app
````sh
npx tsc
node shop/app.ts | shows 'Shoes 2026'
````

It fails with the real error:
````text
shop/app.ts(4,37): error TS2769: No overload matches this call.
  The last overload gave the following error.
    Argument of type 'string | undefined' is not assignable to parameter of type 'string | number'.
      Type 'undefined' is not assignable to type 'string | number'.
````

## 3. What Oopsdex says
````text
❌ TypeScript found no form of the function that fits
   error TS2769: No overload matches this call.
❌ TypeScript doesn't accept this value for the function
   Argument of type 'string | undefined' is not assignable to parameter of type 'string | number'.
````

## 4. Step 4 of the fix

> 4. Check for a value that can be `undefined`, and handle that case first.

````sh
# The day can be undefined, and no form of new Date() takes that.
sed -i 's/new Date(order.day)/new Date(order.day ?? "2026-01-31")/' shop/app.ts
````

Ran with Node.js 26.15.1, typescript 7.1.2.
The error is gone:
````text
Shoes 2026
````
