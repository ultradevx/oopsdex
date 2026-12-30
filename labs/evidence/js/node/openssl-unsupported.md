# An old build tool doesn't work with this Node.js version

Tested on 2026-12-30 with Node.js 26.15.0, npm 11.21.3, webpack 5.114.5.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# An old project. The last version of webpack 4, 4.47, no longer has this problem.
npm install --save-dev webpack@4.46 webpack-cli@4
````

## 2. Run the app
````sh
npm run build
````

It fails with the real error:
````text
> app@1.0.0 build
> webpack --mode=production
node:internal/crypto/hash:136
    this[kHandle] = new _Hash(
                    ^
Error: error:0308010C:digital envelope routines::unsupported
    at new Hash (node:internal/crypto/hash:136:21)
    at Object.createHash (node:crypto:151:10)
    at module.exports (/app/node_modules/webpack/lib/util/createHash.js:135:53)
    at NormalModule._initBuildHash (/app/node_modules/webpack/lib/NormalModule.js:417:16)
    at handleParseError (/app/node_modules/webpack/lib/NormalModule.js:471:10)
    at /app/node_modules/webpack/lib/NormalModule.js:503:5
    at /app/node_modules/webpack/lib/NormalModule.js:358:12
… (1 more lines) …
    at iterateNormalLoaders (/app/node_modules/loader-runner/lib/LoaderRunner.js:214:10)
    at Array.<anonymous> (/app/node_modules/loader-runner/lib/LoaderRunner.js:205:4)
    at Storage.finished (/app/node_modules/enhanced-resolve/lib/CachedInputFileSystem.js:55:16)
    at ReadFileContext.<anonymous> (/app/node_modules/enhanced-resolve/lib/CachedInputFileSystem.js:91:9)
    at ReadFileContext.callback (/app/node_modules/graceful-fs/graceful-fs.js:123:16)
    at ReadFileJob.readFileAfterOneShot [as ondone] (node:fs:519:11) {
  opensslErrorStack: [ 'error:03000086:digital envelope routines::initialization error' ],
  library: 'digital envelope routines',
  reason: 'unsupported',
  code: 'ERR_OSSL_EVP_UNSUPPORTED'
}
Node.js v26.15.0
````

## 3. What Oopsdex says
````text
❌ An old build tool doesn't work with this Node.js version
   digital envelope routines::unsupported
````

## 4. Step 1 of the fix

> 1. Update the build tool: webpack 5, or `react-scripts` 5.

````sh
npm install --save-dev webpack@5 webpack-cli@latest
````

Ran with Node.js 26.15.0, npm 11.21.3, webpack 5.114.5.
The error is gone:
````text
> app@1.0.0 build
> webpack --mode=production
asset main.js 212 KiB [emitted] [minimized] (name: main) 1 related asset
orphan modules 648 KiB [orphan] 8 modules
runtime modules 390 bytes 1 module
./src/index.js + 8 modules 648 KiB [built] [code generated]
webpack 5.114.5 compiled successfully in 1835 ms
````

## 5. Step 2 of the fix

> 2. If you have to stay on webpack 4, its last version works too:
>    `npm install -D webpack@4.47`

````sh
npm install --save-dev webpack@4.47
````

Ran with Node.js 26.15.0, npm 11.21.3, webpack 4.47.0.
The error is gone:
````text
> app@1.0.0 build
> webpack --mode=production
Hash: ca707310d9609c2bf362
Version: webpack 4.47.0
Time: 1683ms
Built at: 12/30/2026 10:23:00 PM
… (10 more lines) …
 [7] ./node_modules/scheduler/index.js 194 bytes {0} [built]
 [8] ./node_modules/scheduler/cjs/scheduler.production.js 9.94 KiB {0} [built]
 [9] ./node_modules/timers-browserify/main.js 1.97 KiB {0} [built]
[10] ./node_modules/setimmediate/setImmediate.js 6.32 KiB {0} [built]
[11] ./node_modules/react-dom/index.js 1.33 KiB {0} [built]
[12] ./node_modules/react-dom/cjs/react-dom.production.js 7.15 KiB {0} [built]
````

## 6. Step 3 of the fix

> 3. If you can't update now, turn the old algorithms back on for the build:
>    - macOS and Linux:
>      `NODE_OPTIONS=--openssl-legacy-provider npm run build`
>    - PowerShell: `$env:NODE_OPTIONS="--openssl-legacy-provider"`, then
>      `npm run build`

````sh
NODE_OPTIONS=--openssl-legacy-provider npm run build
# The same for the next build.
echo 'NODE_OPTIONS=--openssl-legacy-provider webpack --mode=production' >build.sh
npm pkg set scripts.build='sh build.sh'
````

Ran with Node.js 26.15.0, npm 11.21.3, webpack 4.46.0.
The error is gone:
````text
> app@1.0.0 build
> sh build.sh
Hash: b973e1ef030f6d10fefe
Version: webpack 4.46.0
Time: 271ms
Built at: 12/30/2026 10:23:08 PM
… (10 more lines) …
 [7] ./node_modules/scheduler/index.js 194 bytes {0} [built]
 [8] ./node_modules/scheduler/cjs/scheduler.production.js 9.94 KiB {0} [built]
 [9] ./node_modules/timers-browserify/main.js 1.97 KiB {0} [built]
[10] ./node_modules/setimmediate/setImmediate.js 6.32 KiB {0} [built]
[11] ./node_modules/react-dom/index.js 1.33 KiB {0} [built]
[12] ./node_modules/react-dom/cjs/react-dom.production.js 7.15 KiB {0} [built]
````
