# Node.js can't find a package or file

Tested on 2026-12-30 with Node.js 26.15.1, npm 11.21.3, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.5, z3-solver 5.5.0, typescript 7.1.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# The code imports Express, but it isn't in package.json.
npm uninstall express
````

## 2. Run the app
````sh
visit /
````

It fails with the real error:
````text
The web server didn't start:
node:internal/modules/esm/resolve:989
    throw error;
    ^
Error [ERR_MODULE_NOT_FOUND]: Cannot find package 'express' imported from /app/server.js
    at Object.getPackageJSONURL (node:internal/modules/package_json_reader:378:9)
    at packageResolve (node:internal/modules/esm/resolve:751:25)
    at moduleResolve (node:internal/modules/esm/resolve:840:18)
    at defaultResolve (node:internal/modules/esm/resolve:973:11)
    at #cachedDefaultResolve (node:internal/modules/esm/loader:758:20)
    at #resolveAndMaybeBlockOnLoaderThread (node:internal/modules/esm/loader:778:38)
    at ModuleLoader.resolveSync (node:internal/modules/esm/loader:816:56)
    at ModuleLoader.getOrCreateModuleJob (node:internal/modules/esm/loader:655:27)
    at ModuleJobSync.syncLink (node:internal/modules/esm/module_job:328:33)
    at ModuleJobSync.link (node:internal/modules/esm/module_job:626:17) {
  code: 'ERR_MODULE_NOT_FOUND'
}
Node.js v26.15.1
````

## 3. What Oopsdex says
````text
❌ Node.js can't find a package or file
   ERR_MODULE_NOT_FOUND]: Cannot find package 'express' imported from /app/server.js
````

## 4. Step 2 of the fix

> 2. If it still isn't found, it isn't in `package.json`: `npm install express`

````sh
npm install express
````

Ran with Node.js 26.15.1, npm 11.21.3, express 5.3.0.
The error is gone:
````text
Welcome
````
