---
title: OpenGL can't do this call in its current state
match:
  - '(?:^|[^''‘`\w])GL_INVALID_OPERATION|GL_INVALID_OPERATION error generated'
  - '\berr = 1282,|OpenGL [Ee]rror:? (?:0x0?502|1282)\b|\bGL error:? (?:0x0?502|1282)\b'
example:
  - 'OpenGL error: GL_INVALID_OPERATION (0x0502) after glDrawArrays'
  - 'err = 1282,'
links:
  - https://registry.khronos.org/OpenGL-Refpages/gl4/html/glGetError.xhtml
  - https://registry.khronos.org/OpenGL-Refpages/gl4/html/glDebugMessageCallback.xhtml
---

## Cause
A call is correct by itself, but it doesn't fit what is active now. OpenGL keeps the error
until `glGetError()` asks for it. So the real mistake is often further up in the code.

## Fix
1. Find the call. OpenGL 4.3 and newer can tell you at once. With GLFW, write this before
   `glfwCreateWindow`: `glfwWindowHint(GLFW_OPENGL_DEBUG_CONTEXT, GLFW_TRUE);`
   Add this function:
   ```c
   static void APIENTRY on_message(GLenum source, GLenum type, GLuint id,
                                   GLenum severity, GLsizei length,
                                   const GLchar *text, const void *user) {
       if (type == GL_DEBUG_TYPE_ERROR) fprintf(stderr, "OpenGL: %s\n", text);
   }
   ```
   And call this after the OpenGL functions are loaded, for example after `glewInit()`:
   ```c
   glEnable(GL_DEBUG_OUTPUT);
   glEnable(GL_DEBUG_OUTPUT_SYNCHRONOUS);
   glDebugMessageCallback(on_message, NULL);
   ```
   macOS doesn't have this. There, call `glGetError()` after each step. In a browser, the
   console already names the call.
2. If it's `glDrawArrays` or `glDrawElements` in a core profile, no vertex array is
   active. You need one, even for a single triangle:
   ```c
   GLuint vao;
   glGenVertexArrays(1, &vao);
   glBindVertexArray(vao);
   ```
3. If it's `glUniform...`, call `glUseProgram(program)` first. The type must also fit: an
   `int` and a `sampler2D` need `glUniform1i`, and a `float` needs `glUniform1f`.
4. If it's `glUseProgram`, the shaders didn't compile or link. Read the reason with
   `glGetShaderInfoLog` and `glGetProgramInfoLog`.
