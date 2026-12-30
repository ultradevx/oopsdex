---
title: three.js can't start WebGL in this browser
match:
  - 'Error creating WebGL context'
  - 'THREE\.WebGLRenderer: A WebGL context could not be created'
example:
  - 'Error: THREE.WebGLRenderer: Error creating WebGL context.'
  - 'THREE.WebGLRenderer: A WebGL context could not be created. Reason:  Canvas has an existing context of a different type'
links:
  - https://threejs.org/docs/#WebGLRenderer
  - https://developer.mozilla.org/en-US/docs/Web/API/WebGL_API/By_example/Detect_WebGL
---

## Cause
The browser gave three.js no WebGL 2. It is turned off or not possible on this computer,
the canvas is already used for something else, or there is no real browser at all.

## Fix
1. Read the message before it, after "Reason:". `Canvas has an existing context of a
   different type` means that your code called `getContext('2d')` on this canvas. Give
   three.js a canvas of its own.
2. Does it happen on one computer only? In Chrome, open `chrome://gpu` and look for
   "WebGL". Turn on graphics acceleration in the settings, under "System", update the
   graphics driver, and start the browser again.
3. In a test with `jsdom` (Jest, Vitest) there is no WebGL. Test this part in a real
   browser, for example with Playwright, or replace the renderer in the test.
4. Some visitors will never have WebGL. Show them a message, not an empty page:
   ```js
   import WebGL from 'three/addons/capabilities/WebGL.js';

   if (WebGL.isWebGL2Available()) {
     start(); // your code that makes the renderer
   } else {
     document.body.append(WebGL.getWebGL2ErrorMessage());
   }
   ```
