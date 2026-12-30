---
title: GLEW starts before there is an OpenGL context
match: '\bMissing GL version'
example: 'glewInit failed: Missing GL version'
links:
  - https://glew.sourceforge.net/basic.html
  - https://www.glfw.org/docs/latest/context_guide.html#context_current
---

## Cause
`glewInit()` asks OpenGL for its version and gets no answer. There is no OpenGL context
yet, or it isn't active.

## Fix
1. Make the window and its context active first. With GLFW:
   ```c
   GLFWwindow *window = glfwCreateWindow(800, 600, "Demo", NULL, NULL);
   if (window == NULL) {
       fprintf(stderr, "No window\n");
       return 1;
   }
   glfwMakeContextCurrent(window);
   GLenum err = glewInit();
   ```
2. With SDL, call `SDL_GL_CreateContext(window)` before `glewInit()`. The window needs the
   flag `SDL_WINDOW_OPENGL`.
3. If the order is right, check that `window` isn't `NULL`. Then the window is the real
   problem, for example because the graphics driver doesn't have the OpenGL version that
   you asked for. `glfwSetErrorCallback` tells you why.

`glewExperimental = GL_TRUE` doesn't help here. It's for another problem.
