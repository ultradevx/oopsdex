# A file uses require, but Node.js reads it as an ES module

Tested on 2026-12-30 with Node.js 22.24.0, npm 10.9.9.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# Old code in a project with "type": "module".
echo 'Open until 18:00' >hours.txt
write hours.js <<'E'
const fs = require("node:fs");
const path = require("node:path");

const hours = fs.readFileSync(path.join(__dirname, "hours.txt"), "utf8");
console.log(hours);
module.exports = hours;
E
npm pkg set scripts.hours='node hours.js'
````

## 2. Run the app
````sh
npm run hours
````

It fails with the real error:
````text
> app@1.0.0 hours
> node hours.js
file:///app/hours.js:1
const fs = require("node:fs");
           ^
ReferenceError: require is not defined in ES module scope, you can use import instead
This file is being treated as an ES module because it has a '.js' file extension and '/app/package.json' contains "type": "module". To treat it as a CommonJS script, rename it to use the '.cjs' file extension.
    at file:///app/hours.js:1:12
    at ModuleJob.run (node:internal/modules/esm/module_job:343:25)
    at async onImport.tracePromise.__proto__ (node:internal/modules/esm/loader:681:26)
    at async asyncRunEntryPointWithESMLoader (node:internal/modules/run_main:117:5)
Node.js v22.24.0
````

## 3. What Oopsdex says
````text
❌ A file uses require, but Node.js reads it as an ES module
   require is not defined in ES module scope, you can use import instead
````

## 4. Steps 1 and 2 of the fix

> 1. Use `import` instead. This is the best way for new code:
>    ```js
>    import fs from "node:fs";              // const fs = require("fs")
>    import { price } from "./shop.js";     // const { price } = require("./shop")
>    ```
>    For your own files, write the whole name, with `.js` at the end.

> 2. In the same file, change `module.exports = ...` to `export default ...`, and
>    `__dirname` to `import.meta.dirname` (Node.js 20.11 or newer, but not 21.0 and 21.1).

````sh
write hours.js <<'E'
import fs from "node:fs";
import path from "node:path";

const hours = fs.readFileSync(path.join(import.meta.dirname, "hours.txt"), "utf8");
console.log(hours);
export default hours;
E
````

Ran with Node.js 22.24.0, npm 10.9.9.
The error is gone:
````text
> app@1.0.0 hours
> node hours.js
Open until 18:00
````

The same with other versions:

| Node.js | Before | After |
| --- | --- | --- |
| 20.10.0 | the error | doesn't work |
| 20.11.0 | the error | works |
| 21.1.0 | the error | doesn't work |
| 21.2.0 | the error | works |
| 22.24.0 | the error | works |
| 26.15.1 | the error | works |

With Node.js 20.10.0 it fails:
````text
> app@1.0.0 hours
> node hours.js
node:internal/validators:162
    throw new ERR_INVALID_ARG_TYPE(name, 'string', value);
          ^
TypeError [ERR_INVALID_ARG_TYPE]: The "path" argument must be of type string. Received undefined
    at validateString (node:internal/validators:162:11)
    at Object.join (node:path:1175:7)
    at file:///app/hours.js:4:36
    at ModuleJob.run (node:internal/modules/esm/module_job:218:25)
    at async ModuleLoader.import (node:internal/modules/esm/loader:329:24)
    at async loadESM (node:internal/process/esm_loader:34:7)
    at async handleMainPromise (node:internal/modules/run_main:113:12) {
  code: 'ERR_INVALID_ARG_TYPE'
}
Node.js v20.10.0
````

With Node.js 21.1.0 it fails:
````text
> app@1.0.0 hours
> node hours.js
node:internal/validators:162
    throw new ERR_INVALID_ARG_TYPE(name, 'string', value);
          ^
TypeError [ERR_INVALID_ARG_TYPE]: The "path" argument must be of type string. Received undefined
    at validateString (node:internal/validators:162:11)
    at Object.join (node:path:1175:7)
    at file:///app/hours.js:4:36
    at ModuleJob.run (node:internal/modules/esm/module_job:218:25)
    at async ModuleLoader.import (node:internal/modules/esm/loader:329:24)
    at async loadESM (node:internal/process/esm_loader:34:7)
    at async handleMainPromise (node:internal/modules/run_main:113:12) {
  code: 'ERR_INVALID_ARG_TYPE'
}
Node.js v21.1.0
````

## 5. Step 3 of the fix

> 3. If only this file is old code, like a config file, rename it so that it ends with
>    `.cjs`. Then `require` works in it.

````sh
mv hours.js hours.cjs
npm pkg set scripts.hours='node hours.cjs'
````

Ran with Node.js 22.24.0, npm 10.9.9.
The error is gone:
````text
> app@1.0.0 hours
> node hours.cjs
Open until 18:00
````
