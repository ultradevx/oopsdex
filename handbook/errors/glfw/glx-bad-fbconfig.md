---
title: GLFW can't make a window with this OpenGL version
match:
  - '(?:GLX: Failed to create context: \w|WGL: Driver does not support OpenGL version \d)'
  - 'EGL: Failed to create context: Arguments are inconsistent'
example:
  - 'GLFW Error 65543: GLX: Failed to create context: GLXBadFBConfig'
  - 'GLFW Error 65543: EGL: Failed to create context: Arguments are inconsistent'
links:
  - https://www.glfw.org/docs/latest/window_guide.html#window_hints_ctx
  - https://docs.mesa3d.org/envvars.html
---

## Cause
The program asks for an OpenGL version that the graphics driver doesn't have. Or Linux
can't find the driver at all.

## Fix
1. See which version the driver has. On Ubuntu and Debian, `glxinfo` is in the package
   `mesa-utils`:
   `glxinfo -B | grep "core profile version"`
2. If you wrote the program, ask for this version or a lower one. 3.3 is enough for most
   programs:
   ```c
   glfwWindowHint(GLFW_CONTEXT_VERSION_MAJOR, 3);
   glfwWindowHint(GLFW_CONTEXT_VERSION_MINOR, 3);
   glfwWindowHint(GLFW_OPENGL_PROFILE, GLFW_OPENGL_CORE_PROFILE);
   GLFWwindow *window = glfwCreateWindow(800, 600, "Demo", NULL, NULL);
   ```
   Write the hints before `glfwCreateWindow`.
3. If the output also has `MESA-LOADER: failed to open`, the driver is missing:
   `sudo apt install libgl1-mesa-dri`
4. If you didn't write the program, update the graphics driver. An old graphics card may
   never get the version. On Linux, Mesa can then draw with the processor, but it's slow:
   `LIBGL_ALWAYS_SOFTWARE=1 ./app`

`MESA_GL_VERSION_OVERRIDE=4.6` only changes the number. The window opens, but the
functions of 4.6 can still be missing, and the program can crash later.
