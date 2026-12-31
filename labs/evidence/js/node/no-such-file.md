# Node.js doesn't find a file or folder

Tested on 2026-12-30 with Node.js 22.24.0.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# The file is next to the code, but the command runs in another folder.
write shop/config.json <<'E'
{ "name": "The corner shop" }
E
write shop/name.js <<'E'
import fs from "node:fs";

const file = "./config.json";
console.log(JSON.parse(fs.readFileSync(file, "utf8")).name);
E
````

## 2. Run the app
````sh
node shop/name.js
````

It fails with the real error:
````text
node:fs:440
    return binding.readFileUtf8(path, stringToFlags(options.flag));
                   ^
Error: ENOENT: no such file or directory, open './config.json'
    at Object.readFileSync (node:fs:440:20)
    at file:///app/shop/name.js:4:27
    at ModuleJob.run (node:internal/modules/esm/module_job:343:25)
    at async onImport.tracePromise.__proto__ (node:internal/modules/esm/loader:681:26)
    at async asyncRunEntryPointWithESMLoader (node:internal/modules/run_main:117:5) {
  errno: -2,
  code: 'ENOENT',
  syscall: 'open',
  path: './config.json'
}
Node.js v22.24.0
````

## 3. What Oopsdex says
````text
❌ Node.js doesn't find a file or folder
   Error: ENOENT: no such file or directory, open './config.json'
````

## 4. Step 1 of the fix

> 1. Start the path at the folder of your code. In a file with `require`:
>    ```js
>    const path = require("node:path");
>    const file = path.join(__dirname, "config.json");
>    ```
>    In a file with `import` (Node.js 20.11 or newer, but not 21.0 and 21.1):
>    ```js
>    import path from "node:path";
>    const file = path.join(import.meta.dirname, "config.json");
>    ```

````sh
sed -i -e '1i import path from "node:path";' \
  -e 's|^const file = .*|const file = path.join(import.meta.dirname, "config.json");|' shop/name.js
````

Ran with Node.js 22.24.0.
The error is gone:
````text
The corner shop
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
node:internal/validators:162
    throw new ERR_INVALID_ARG_TYPE(name, 'string', value);
          ^
TypeError [ERR_INVALID_ARG_TYPE]: The "path" argument must be of type string. Received undefined
    at validateString (node:internal/validators:162:11)
    at Object.join (node:path:1175:7)
    at file:///app/shop/name.js:4:19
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
node:internal/validators:162
    throw new ERR_INVALID_ARG_TYPE(name, 'string', value);
          ^
TypeError [ERR_INVALID_ARG_TYPE]: The "path" argument must be of type string. Received undefined
    at validateString (node:internal/validators:162:11)
    at Object.join (node:path:1175:7)
    at file:///app/shop/name.js:4:19
    at ModuleJob.run (node:internal/modules/esm/module_job:218:25)
    at async ModuleLoader.import (node:internal/modules/esm/loader:329:24)
    at async loadESM (node:internal/process/esm_loader:34:7)
    at async handleMainPromise (node:internal/modules/run_main:113:12) {
  code: 'ERR_INVALID_ARG_TYPE'
}
Node.js v21.1.0
````
