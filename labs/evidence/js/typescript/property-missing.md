# TypeScript misses a value that this type needs

Tested on 2026-12-29 with Node.js 26.15.0, npm 11.21.3, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.5, z3-solver 5.5.0, typescript 7.1.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
use_typescript
write shop/app.ts <<'E'
interface Product { name: string; price: number }

const shoes: Product = { name: "Shoes" };
console.log(shoes.name, "cost", shoes.price);
E
````

## 2. Run the app
````sh
npx tsc
node shop/app.ts
````

It fails with the real error:
````text
shop/app.ts(3,7): error TS2741: Property 'price' is missing in type '{ name: string; }' but required in type 'Product'.
````

## 3. What Oopsdex says
````text
❌ TypeScript misses a value that this type needs
   Property 'price' is missing in type '{ name: string; }' but required in type 'Product'.
````

## 4. Apply the fix
````sh
sed -i 's/name: "Shoes" }/name: "Shoes", price: 20 }/' shop/app.ts
````

## 5. Run it again
The error is gone:
````text
Shoes cost 20
````
