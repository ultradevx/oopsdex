---
title: WebGL may not use a picture from another website
match:
  - '(image|canvas|video) element contains cross-origin data, and may not be loaded'
  - 'Failed to execute .tex(Sub)?Image[23]D. on .+ Tainted canvases may not be loaded'
example:
  - 'SecurityError: Failed to execute ''texImage2D'' on ''WebGLRenderingContext'': The image element contains cross-origin data, and may not be loaded.'
  - 'THREE.WebGLState: SecurityError: Failed to execute ''texSubImage2D'' on ''WebGL2RenderingContext'': Tainted canvases may not be loaded.'
links:
  - https://developer.mozilla.org/en-US/docs/Web/API/WebGL_API/Tutorial/Using_textures_in_WebGL#cross-domain_textures
  - https://developer.mozilla.org/en-US/docs/Web/HTML/How_to/CORS_enabled_image
---

## Cause
The picture comes from another address than your page, and was loaded without asking for
permission (CORS). The browser shows it, but WebGL may not read it. The same happens with
a video, with a canvas on which you drew such a picture, and with every picture of a page
that you opened as a file.

## Fix
1. Does the address of your page start with `file://`? Then start a small web server in
   its folder: `python3 -m http.server`
   Open `http://localhost:8000` and your page there.
2. The easiest way for a real site: put the picture on your own server, with the same
   address as the page.
3. Otherwise ask for permission. In three.js, `TextureLoader` already does it:
   ```js
   const texture = await new THREE.TextureLoader().loadAsync(url);
   ```
   For your own `Image`, set `crossOrigin` before `src`:
   ```js
   const img = new Image();
   img.crossOrigin = 'anonymous';
   img.src = url;
   ```
4. The server of the picture must also allow it, with this header:
   `Access-Control-Allow-Origin: https://your-page.example`
   Without it, the error is now "blocked by CORS policy". Only the owner of that server
   can change this. If it isn't yours, use step 2, if you may copy the picture.
