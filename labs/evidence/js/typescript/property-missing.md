# TypeScript misses a value that this type needs

Tested on 2026-12-30 with Node.js 26.15.1, npm 11.21.3, express 5.3.0, @electric-sql/pglite 0.6.4, webpack 5.114.5, z3-solver 5.5.0, typescript 7.1.2.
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

## 4. Step 1 of the fix

> 1. Add the value. In React: `<Card title="Hello" />`. In an object:
>    `const card: Props = { title: "Hello" };`

````sh
sed -i 's/name: "Shoes" }/name: "Shoes", price: 20 }/' shop/app.ts
````

Ran with Node.js 26.15.1, typescript 7.1.2.
The error is gone:
````text
Shoes cost 20
````

## 5. Step 2 of the fix

> 2. If it may really be missing, put a `?` in the type:
>    ```ts
>    interface Props {
>      title?: string;
>    }
>    ```
>    Everywhere else, `title` can then be `undefined`. In React, you can give it a value for
>    this case: `function Card({ title = "No title" }: Props)`

````sh
# Now the price can be undefined, and the code has to say something else then.
sed -i -e 's/price: number/price?: number/' -e 's/shoes.price/shoes.price ?? "a price that comes later"/' shop/app.ts
````

Ran with Node.js 26.15.1, typescript 7.1.2.
The error is gone:
````text
Shoes cost a price that comes later
````
