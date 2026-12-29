# TypeScript says that a value can be undefined or null

Tested on 2026-12-29 with Node.js 26.15.0, npm 11.21.3, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.5, z3-solver 5.5.0, typescript 7.1.2.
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

## 4. Apply the fix
````sh
sed -i '/^console.log/i if (!user) throw new Error("User not found");' shop/app.ts
````

## 5. Run it again
The error is gone:
````text
Hello Ana
````
