---
title: An OpenGL shader (GLSL) doesn't compile
match:
  - 'ERROR: (?:0|[^ ]+\.(?:vert|frag|comp|geom|tesc|tese|glsl)):\d+: '
  - '\.(?:vert|frag|comp|geom|tesc|tese|glsl):\d+: error: '
  - '\b\d+:\d+\(\d+\): (?:preprocessor )?error: |\b0\(\d+\) : error C\d{4}: '
example:
  - 'ERROR: 0:7: ''texture2D'' : no matching overloaded function found'
  - '0:7(10): error: no function with name ''texture2D'''
  - 'shader.frag:7: error: ''colour'' : undeclared identifier'
links:
  - https://registry.khronos.org/OpenGL-Refpages/gl4/html/glGetShaderInfoLog.xhtml
  - https://registry.khronos.org/OpenGL-Refpages/gl4/html/texture.xhtml
---

## Cause
The graphics driver found a mistake in the shader. In `0:7`, the line is 7. The `0` only
means the first piece of source code. Each driver writes the message in another way, and
some allow more than others.

## Fix
1. Look at the `#version` line. Without it, you get a very old GLSL, and `in`, `out` and
   `texture` don't work. It must be the first line of the shader:
   - On a computer: `#version 330 core`
   - In a browser (WebGL 2) and on phones: `#version 300 es`. In JavaScript, write it
     directly after the backtick. Even an empty line above it is an error.
2. `no matching overloaded function` or `no function with name` means that the function
   doesn't exist in this version, or gets the wrong types. In newer versions, `texture2D`
   is called `texture`:
   ```glsl
   color = texture(image, uv);
   ```
3. `undeclared` means a typo, or a missing `uniform`, `in` or `out` line.
4. `cannot convert` and `cannot be assigned` mean that the types don't fit. GLSL rarely
   changes them for you. `int(1.5)` makes an `int`, and `v.rgb` turns a `vec4` into a
   `vec3`.
5. `GLSL 4.60 is not supported` means that the driver doesn't know your `#version`. Write
   a lower number, like `330 core`.
6. `requires location` and `requires layout(binding=X)` come from Vulkan. There, each
   `in`, `out` and texture needs a number:
   ```glsl
   layout(location = 0) in vec2 uv;
   layout(binding = 0) uniform sampler2D image;
   ```

Fix the first error, and compile again. The others often come from it.

To check a shader file without starting your program, use `glslangValidator`. On Ubuntu,
it's in the package `glslang-tools`: `glslangValidator shader.frag`
