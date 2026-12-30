# TypeScript doesn't know this field on the type

Tested on 2026-12-30 with Node.js 26.15.1, npm 11.21.3, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.5, z3-solver 5.5.0, typescript 7.1.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
use_typescript
write shop/app.ts <<'E'
interface User { name: string }

const user: User = JSON.parse('{ "name": "Ana", "age": 30 }');
console.log(user.name, "is", user.age);
E
````

## 2. Run the app
````sh
npx tsc
node shop/app.ts
````

It fails with the real error:
````text
shop/app.ts(4,35): error TS2339: Property 'age' does not exist on type 'User'.
````

## 3. What Oopsdex says
````text
❌ TypeScript doesn't know this field on the type
   Property 'age' does not exist on type 'User'.
````

## 4. Step 2 of the fix

> 2. If the data really has this field, add it to the type. Put `?` if it can be missing:
>    ```ts
>    interface User { name: string; age?: number }
>    ```

````sh
# The data really has this field, so the type needs it.
sed -i 's/{ name: string }/{ name: string; age?: number }/' shop/app.ts
````

Ran with Node.js 26.15.1, typescript 7.1.2.
The error is gone:
````text
Ana is 30
````
