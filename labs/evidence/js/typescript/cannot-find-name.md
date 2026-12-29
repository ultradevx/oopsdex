# TypeScript doesn't know this name

Tested on 2026-12-29 with Node.js 26.15.0, npm 11.21.3, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.5, z3-solver 5.5.0, typescript 7.1.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
use_typescript
# TypeScript doesn't know what only Node.js has.
npm uninstall --save-dev @types/node
sed -i '/"types"/d' tsconfig.json
write shop/app.ts <<'E'
console.log("The shop runs on", process.platform);
E
````

## 2. Run the app
````sh
npx tsc
node shop/app.ts
````

It fails with the real error:
````text
shop/app.ts(1,33): error TS2591: Cannot find name 'process'. Do you need to install type definitions for node? Try `npm i --save-dev @types/node` and then add 'node' to the types field in your tsconfig.
````

## 3. What Oopsdex says
````text
❌ TypeScript doesn't know this name
   Cannot find name 'process'. Do you need to install type definitions for node? Try `npm i --save-dev @types/node` and then add 'node' to the types field in your …
````

## 4. Apply the fix
````sh
npm install --save-dev @types/node
# TypeScript 6 and newer only load the types that are named here.
sed -i 's/"compilerOptions": {/&\n    "types": ["node"],/' tsconfig.json
````

## 5. Run it again
The error is gone:
````text
The shop runs on linux
````
