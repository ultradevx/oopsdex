---
title: A shader for three.js has a mistake and doesn't compile
match: 'THREE\.WebGLProgram: [Ss]hader [Ee]rror'
example: 'THREE.WebGLProgram: Shader Error 0 - VALIDATE_STATUS false'
links: https://threejs.org/docs/#ShaderMaterial
---

## Cause
The code of a shader (GLSL) can't be used, so the object isn't drawn. Mostly it is your
own code, in a `ShaderMaterial` or in `onBeforeCompile`.

## Fix
Read the lines below this one. `ERROR: 0:59: 'time' : undeclared identifier` names the
problem, and the line with `>` in front is the wrong one. `Material Name` shows which
material it is, if you gave it a `name`.

- `undeclared identifier`: declare the name in the shader. A value in `uniforms` needs
  this line too: `uniform float time;`
- `cannot convert from 'const int' to 'highp float'`: write numbers with a point, `1.0`
  instead of `1`.
- `varying vUv does not match any VERTEX varying`: set it in the vertex shader too:
  ```glsl
  varying vec2 vUv;
  void main() {
    vUv = uv;
    gl_Position = projectionMatrix * modelViewMatrix * vec4(position, 1.0);
  }
  ```
- `texture image units count exceeds MAX_TEXTURE_IMAGE_UNITS`: the material uses too many
  textures. Each light with a shadow needs one. Set `castShadow` only for a few lights.

Don't set `renderer.debug.checkShaderErrors = false` to hide this. The object is still
missing.
