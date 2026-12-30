# Node.js ran out of memory

Tested on 2026-12-30 with Node.js 26.15.1, npm 11.21.3, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.5, z3-solver 5.5.0, typescript 7.1.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# A limit that is too low for webpack, like on a small server.
echo 'NODE_OPTIONS=--max-old-space-size=20 npm run build' >build.sh
````

## 2. Run the app
````sh
bash build.sh
````

It fails with the real error:
````text
> app@1.0.0 build
> webpack --mode=production
<--- Last few GCs --->
42[30226:0x55d9940d1000]      224 ms: Incremental Mark-Compact (reduce) 19.2 (20.0) -> 18.2 (20.0) MB, pooled: 0.0 MB, 4.85 / 0.00 ms (+ 0.0 ms in 0 steps since start of marking, biggest step 0.0 ms, walltime since start
FATAL ERROR: Reached heap limit Allocation failed - JavaScript heap out of memory
----- Native stack trace -----
 1: 0x55d97dcb7385  [webpack]
 2: 0x55d97dcb7610 node::OOMErrorHandler(char const*, v8::OOMDetails const&) [webpack]
 3: 0x55d97e184cd4  [webpack]
 4: 0x55d97e4046a7  [webpack]
 5: 0x55d97e40280a  [webpack]
 6: 0x55d97e342ca7  [webpack]
 7: 0x55d97e8a4323  [webpack]
 8: 0x55d97efd6436  [webpack]
Aborted
````

## 3. What Oopsdex says
````text
❌ Node.js ran out of memory
   JavaScript heap out of memory
````

## 4. Step 1 of the fix

> 1. For a build, allow more memory (the number is in MB):
>    - macOS and Linux: `NODE_OPTIONS=--max-old-space-size=4096 npm run build`
>    - PowerShell: `$env:NODE_OPTIONS="--max-old-space-size=4096"`, then
>      `npm run build`

````sh
echo 'NODE_OPTIONS=--max-old-space-size=4096 npm run build' >build.sh
````

Ran with Node.js 26.15.1, npm 11.21.3, webpack 5.114.5.
The error is gone:
````text
> app@1.0.0 build
> webpack --mode=production
asset main.js 212 KiB [emitted] [minimized] (name: main) 1 related asset
orphan modules 648 KiB [orphan] 8 modules
runtime modules 390 bytes 1 module
./src/index.js + 8 modules 648 KiB [built] [code generated]
webpack 5.114.5 compiled successfully in 1970 ms
````
