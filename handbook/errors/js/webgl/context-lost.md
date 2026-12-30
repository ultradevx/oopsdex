---
title: The browser took the graphics card away from three.js
match:
  - 'THREE\.WebGLRenderer: Context Lost'
  - 'Too many active WebGL contexts\. Oldest context will be lost'
example:
  - 'THREE.WebGLRenderer: Context Lost.'
  - 'WARNING: Too many active WebGL contexts. Oldest context will be lost.'
links:
  - https://threejs.org/docs/#WebGLRenderer
  - https://developer.mozilla.org/en-US/docs/Web/API/WebGL_API/WebGL_best_practices#lose_contexts_eagerly
---

## Cause
Every `WebGLRenderer` takes a WebGL context. A page may only have a few, for example 16
in Chrome. One more, and the oldest canvas stops drawing. A crash of the graphics driver,
or too little memory on the graphics card, gives the same message.

## Fix
1. Does the browser also say "Too many active WebGL contexts"? Make one renderer, and use
   it for all scenes. Don't make a new one in each render of a component, or for each
   picture in a list.
2. If you remove the canvas from the page, free its context too. `dispose()` alone isn't
   enough:
   ```js
   renderer.setAnimationLoop(null);
   renderer.dispose();
   renderer.forceContextLoss();
   renderer.domElement.remove();
   ```
   Do this only if you no longer need the canvas. It can't be used for a new renderer.
3. Is "Context Restored" the next message? Then the graphics card is back, and three.js
   goes on with the next frame. If you draw only once, draw again after the event
   `webglcontextrestored` of the canvas.
4. If it happens again and again with one renderer, use smaller textures and fewer
   objects, and update the graphics driver.

With React Three Fiber, some versions print this when a `<Canvas>` leaves the page. If
nothing is missing on the screen, you can ignore it.
