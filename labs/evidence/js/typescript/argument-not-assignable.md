# TypeScript doesn't accept this value for the function

Tested on 2026-12-29 with Node.js 26.15.0, npm 11.21.3, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.5, z3-solver 5.5.0, typescript 7.1.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
use_typescript
write shop/app.ts <<'E'
function connect(key: string) {
  return `Connected with a key of ${key.length} letters`;
}

console.log(connect(process.env.API_KEY));
E
````

## 2. Run the app
````sh
npx tsc
API_KEY=secret node shop/app.ts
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

## 4. Apply the fix
````sh
write shop/app.ts <<'E'
function connect(key: string) {
  return `Connected with a key of ${key.length} letters`;
}

const key = process.env.API_KEY;
if (!key) throw new Error("API_KEY is not set");
console.log(connect(key));
E
````

## 5. Run it again
The error is gone:
````text
Connected with a key of 6 letters
````
