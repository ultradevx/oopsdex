# TypeScript doesn't accept this value for the function

Tested on 2026-12-30 with Node.js 26.15.1, npm 11.21.3, express 5.3.0, @electric-sql/pglite 0.6.4, webpack 5.114.5, z3-solver 5.5.0, typescript 7.1.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
use_typescript
write shop/app.ts <<'E'
function connect(host: string) {
  return `Connected to ${host}`;
}

console.log(connect(process.env.HOST));
E
````

## 2. Run the app
````sh
npx tsc
HOST=shop.example node shop/app.ts
# And without the setting. Only a clear message or a good default is fine.
{ env -u HOST node shop/app.ts 2>&1 || true; } | grep -xE 'Connected to localhost|Error: HOST is not set'
````

It fails with the real error:
````text
shop/app.ts(5,21): error TS2345: Argument of type 'string | undefined' is not assignable to parameter of type 'string'.
  Type 'undefined' is not assignable to type 'string'.
````

## 3. What Oopsdex says
````text
❌ TypeScript doesn't accept this value for the function
   Argument of type 'string | undefined' is not assignable to parameter of type 'string'.
````

## 4. Step 1 of the fix

> 1. If the app can't work without the value, check it first and stop with a clear message:
>    ```ts
>    const key = process.env.API_KEY;
>    if (!key) throw new Error("API_KEY is not set");
>    connect(key);
>    ```
>    After the check, TypeScript knows that `key` is a `string`.

````sh
write shop/app.ts <<'E'
function connect(host: string) {
  return `Connected to ${host}`;
}

const host = process.env.HOST;
if (!host) throw new Error("HOST is not set");
console.log(connect(host));
E
````

Ran with Node.js 26.15.1, typescript 7.1.2.
The error is gone:
````text
Connected to shop.example
Error: HOST is not set
````

## 5. Step 2 of the fix

> 2. If there is a good default, use it: `connect(process.env.HOST ?? "localhost")`.
>    Don't do this for a password or a key.

````sh
sed -i 's/process.env.HOST/process.env.HOST ?? "localhost"/' shop/app.ts
````

Ran with Node.js 26.15.1, typescript 7.1.2.
The error is gone:
````text
Connected to shop.example
Connected to localhost
````
