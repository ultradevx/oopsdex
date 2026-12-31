---
title: An OpenGL framebuffer has a texture that it can't use
match:
  - 'FRAMEBUFFER_INCOMPLETE_ATTACHMENT|[Ff]ramebuffer.*\b(?:0x8[Cc][Dd]6|36054)\b'
  - 'Framebuffer is incomplete: Attachment '
example:
  - 'Framebuffer is not complete: GL_FRAMEBUFFER_INCOMPLETE_ATTACHMENT (0x8CD6)'
  - 'GL_INVALID_FRAMEBUFFER_OPERATION: glClear: Framebuffer is incomplete: Attachment has zero size.'
links:
  - https://registry.khronos.org/OpenGL-Refpages/gl4/html/glCheckFramebufferStatus.xhtml
  - https://registry.khronos.org/OpenGL-Refpages/gl4/html/glFramebufferTexture.xhtml
---

## Cause
A texture or renderbuffer of the framebuffer has no size yet, or its format doesn't fit
the place where you attached it.

## Fix
1. Give the texture a size and a format, and attach it after that:
   ```c
   glBindTexture(GL_TEXTURE_2D, texture);
   glTexImage2D(GL_TEXTURE_2D, 0, GL_RGBA8, width, height, 0,
                GL_RGBA, GL_UNSIGNED_BYTE, NULL);
   glFramebufferTexture2D(GL_FRAMEBUFFER, GL_COLOR_ATTACHMENT0,
                          GL_TEXTURE_2D, texture, 0);
   ```
   In a browser (WebGL), it's the same with `gl.` in front, like `gl.texImage2D`.
2. Print `width` and `height`. Both must be more than 0. When a window is minimized, its
   size is 0. Don't make the framebuffer again at that moment.
3. Use the right place for the format:
   - Colors, like `GL_RGBA8` or `GL_RGBA16F`: `GL_COLOR_ATTACHMENT0`
   - `GL_DEPTH_COMPONENT24`: `GL_DEPTH_ATTACHMENT`
   - `GL_DEPTH24_STENCIL8`: `GL_DEPTH_STENCIL_ATTACHMENT`
4. The last number of `glFramebufferTexture2D` is the level of the texture. If you didn't
   make smaller versions (mipmaps) of it, it must be `0`.
