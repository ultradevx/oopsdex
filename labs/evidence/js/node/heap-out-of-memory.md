# Node.js ran out of memory

Tested on 2026-12-30 with Node.js 26.15.0, npm 11.21.3, webpack 5.114.5.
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
09[5366:0x55d034b18000]      344 ms: Incremental Mark-Compact (reduce) 19.4 (20.5) -> 18.1 (20.0) MB, pooled: 0.0 MB, 1.31 / 0.00 ms (+ 0.1 ms in 4 steps since start of marking, biggest step 0.0 ms, walltime since start 
FATAL ERROR: Reached heap limit Allocation failed - JavaScript heap out of memory
----- Native stack trace -----
 1: 0x55d02c314385  [webpack]
 2: 0x55d02c314610 node::OOMErrorHandler(char const*, v8::OOMDetails const&) [webpack]
 3: 0x55d02c7cc094  [webpack]
 4: 0x55d02ca4ba67  [webpack]
 5: 0x55d02ca49bca  [webpack]
 6: 0x55d02c98a067  [webpack]
 7: 0x55d02ceeae23  [webpack]
 8: 0x55d02d61d436  [webpack]
Aborted (core dumped)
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

Ran with Node.js 26.15.0, npm 11.21.3, webpack 5.114.5.
The error is gone:
````text
> app@1.0.0 build
> webpack --mode=production
asset main.js 212 KiB [emitted] [minimized] (name: main) 1 related asset
orphan modules 648 KiB [orphan] 8 modules
runtime modules 390 bytes 1 module
./src/index.js + 8 modules 648 KiB [built] [code generated]
webpack 5.114.5 compiled successfully in 1789 ms
````
