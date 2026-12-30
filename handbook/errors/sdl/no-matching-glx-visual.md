---
title: SDL can't get the OpenGL settings that you ask for
match: 'Couldn''t find matching GLX visual'
example: 'SDL_CreateWindow failed: Couldn''t find matching GLX visual'
links:
  - https://wiki.libsdl.org/SDL2/SDL_GL_SetAttribute
  - https://wiki.libsdl.org/SDL3/SDL_GL_SetAttribute
---

## Cause
With `SDL_GL_SetAttribute`, the program asks for a depth, colors or a number of samples.
The graphics driver doesn't have this combination.

## Fix
1. Ask for less. A depth of 24 and 8 bits per color work almost everywhere. A depth of 32
   often doesn't, and neither do 16 bits per color.
2. Often the smooth edges (`SDL_GL_MULTISAMPLESAMPLES`) are the reason. Try without them
   if the window doesn't open:
   ```c
   SDL_GL_SetAttribute(SDL_GL_DEPTH_SIZE, 24);
   SDL_GL_SetAttribute(SDL_GL_MULTISAMPLEBUFFERS, 1);
   SDL_GL_SetAttribute(SDL_GL_MULTISAMPLESAMPLES, 4);
   SDL_Window *window = SDL_CreateWindow("Game", 0, 0, 640, 480, SDL_WINDOW_OPENGL);
   if (window == NULL) {
       SDL_GL_SetAttribute(SDL_GL_MULTISAMPLEBUFFERS, 0);
       SDL_GL_SetAttribute(SDL_GL_MULTISAMPLESAMPLES, 0);
       window = SDL_CreateWindow("Game", 0, 0, 640, 480, SDL_WINDOW_OPENGL);
   }
   ```
   In SDL3, `SDL_CreateWindow` has no `0, 0` for the position.
3. `glxinfo` (in the package `mesa-utils`) lists what exists. In the table `GLX Visuals`,
   `dp th` is the depth, and `ms ns` is the number of samples.
4. You didn't write the program? Then look in its settings, and turn off anti-aliasing
   (often called MSAA). It uses samples.

Set these values before `SDL_CreateWindow`. Later, they do nothing for this window.
