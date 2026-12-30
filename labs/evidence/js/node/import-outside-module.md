# A file uses import, but Node.js doesn't read it as a module

Tested on 2026-12-30 with Node.js 26.15.1, npm 11.21.3, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.5, z3-solver 5.5.0, typescript 7.1.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# New versions of "npm init" write this. The shop uses import.
npm pkg set type=commonjs
````

## 2. Run the app
````sh
serve npm start
page / | shows Welcome
````

It fails with the real error:
````text
The web server didn't start:
> app@1.0.0 start
> node server.js
(node:620) Warning: Failed to load the ES module: /app/server.js. Make sure to set "type": "module" in the nearest package.json file or use the .mjs extension.
(Use `node --trace-warnings ...` to show where the warning was created)
/app/server.js:1
import express from 'express';
^^^^^^
SyntaxError: Cannot use import statement outside a module
    at wrapSafe (node:internal/modules/cjs/loader:1900:18)
    at Module._compile (node:internal/modules/cjs/loader:1942:20)
    at Object..js (node:internal/modules/cjs/loader:2108:10)
    at Module.load (node:internal/modules/cjs/loader:1690:32)
    at Module._load (node:internal/modules/cjs/loader:1480:12)
    at wrapModuleLoad (node:internal/modules/cjs/loader:261:19)
    at Module.executeUserEntryPoint [as runMain] (node:internal/modules/run_main:173:5)
    at node:internal/main/run_main_module:33:47
Node.js v26.15.1
````

## 3. What Oopsdex says
````text
❌ A file uses import, but Node.js doesn't read it as a module
   Cannot use import statement outside a module
````

## 4. Step 1 of the fix

> 1. To use `import` in the whole project, run `npm pkg set type=module`. Files that use
>    `require` stop working then. Change them to `import`, or rename them to `.cjs`.

````sh
npm pkg set type=module
````

Ran with Node.js 26.15.1, npm 11.21.3, express 5.3.0.
The error is gone:
````text
Welcome
````

## 5. Step 2 of the fix

> 2. To use it in one file only, rename the file from `.js` to `.mjs`.

````sh
mv server.js server.mjs
npm pkg set scripts.start='node server.mjs'
````

Ran with Node.js 26.15.1, npm 11.21.3, express 5.3.0.
The error is gone:
````text
Welcome
````

## 6. Step 3 of the fix

> 3. To stay with CommonJS, load the package the other way:
>    `const express = require("express")`

````sh
sed -i "s/^import express from 'express'/const express = require('express')/" server.js
````

Ran with Node.js 26.15.1, npm 11.21.3, express 5.3.0.
The error is gone:
````text
Welcome
````
