# TypeScript says that a value can be undefined or null

Tested on 2026-12-30 with Node.js 26.15.1, npm 11.21.3, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.5, z3-solver 5.5.0, typescript 7.1.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
use_typescript
write shop/app.ts <<'E'
const users = [{ id: 1, name: "Ana" }];

const user = users.find((u) => u.id === 1);
console.log("Hello", user.name);
E
````

## 2. Run the app
````sh
npx tsc
node shop/app.ts
````

It fails with the real error:
````text
shop/app.ts(4,22): error TS18048: 'user' is possibly 'undefined'.
````

## 3. What Oopsdex says
````text
❌ TypeScript says that a value can be undefined or null
   is possibly 'undefined'.
````

## 4. Step 1 of the fix

> 1. Check the value first. After the `if`, TypeScript knows that it exists:
>    ```ts
>    const user = users.find((u) => u.id === id);
>    if (!user) throw new Error("User not found");
>    console.log(user.name);
>    ```

````sh
sed -i '/^console.log/i if (!user) throw new Error("User not found");' shop/app.ts
````

Ran with Node.js 26.15.1, typescript 7.1.2.
The error is gone:
````text
Hello Ana
````

## 5. Step 2 of the fix

> 2. If it may be missing, use `?.` and a default with `??`:
>    `const name = user?.name ?? "guest"`

````sh
sed -i 's/user.name/user?.name ?? "guest"/' shop/app.ts
````

Ran with Node.js 26.15.1, typescript 7.1.2.
The error is gone:
````text
Hello Ana
````
