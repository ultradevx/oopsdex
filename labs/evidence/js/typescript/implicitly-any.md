# TypeScript doesn't know the type of this parameter

Tested on 2026-12-30 with Node.js 26.15.1, npm 11.21.3, express 5.3.0, @electric-sql/pglite 0.6.4, webpack 5.114.5, z3-solver 5.5.0, typescript 7.1.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
use_typescript
write shop/app.ts <<'E'
interface User { name: string }

function greet(user) {
  return "Hello " + user.name;
}

console.log(greet({ name: "Ana" }));
E
````

## 2. Run the app
````sh
npx tsc
node shop/app.ts
````

It fails with the real error:
````text
shop/app.ts(3,16): error TS7006: Parameter 'user' implicitly has an 'any' type.
````

## 3. What Oopsdex says
````text
❌ TypeScript doesn't know the type of this parameter
   Parameter 'user' implicitly has an 'any' type.
````

## 4. Step 1 of the fix

> 1. Write the type after the name:
>    ```ts
>    interface User { name: string }
>
>    function greet(user: User) {
>      return "Hello " + user.name;
>    }
>    ```

````sh
sed -i 's/greet(user)/greet(user: User)/' shop/app.ts
````

Ran with Node.js 26.15.1, typescript 7.1.2.
The error is gone:
````text
Hello Ana
````

## 5. Step 5 of the fix

> 5. If you really don't know the type, write `unknown`. TypeScript then makes you check the
>    value before you use it.

````sh
write shop/app.ts <<'E'
function greet(user: unknown) {
  if (user && typeof user === "object" && "name" in user) return "Hello " + user.name;
  return "Hello guest";
}

console.log(greet({ name: "Ana" }));
E
````

Ran with Node.js 26.15.1, typescript 7.1.2.
The error is gone:
````text
Hello Ana
````
