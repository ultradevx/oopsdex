---
title: GLFW finds no screen for the window
match:
  - 'X11: (?:The DISPLAY environment variable is missing|Failed to open display)'
  - 'Failed to detect any supported platform'
example:
  - 'GLFW Error 65544: X11: The DISPLAY environment variable is missing'
  - 'GLFW Error 65550: Failed to detect any supported platform'
links:
  - https://www.glfw.org/docs/latest/intro_guide.html#platform
  - https://learn.microsoft.com/en-us/windows/wsl/tutorials/gui-apps
---

## Cause
A window needs a screen, and GLFW finds none. This is normal over SSH, in Docker, on a
server and in CI. On Linux, `DISPLAY` or `WAYLAND_DISPLAY` says which screen to use.

## Fix
1. In Docker, on a server or in CI, use a screen that only exists in memory:
   ```sh
   sudo apt install xvfb
   xvfb-run -a ./app
   ```
2. Over SSH, `-X` shows the window on your own computer: `ssh -X user@server`
   Your computer needs an X server for that. Linux desktops have one.
3. On a computer with a screen, start the program in a terminal on the desktop.
   `echo $DISPLAY` must show something like `:0` there.
4. In WSL, run `wsl --update` in PowerShell, then `wsl --shutdown`, and open WSL again.
   Save your work first: `wsl --shutdown` stops everything that runs in WSL.
5. For a test that needs no real window, GLFW 3.4 can do without a screen. Write this
   before `glfwInit()`:
   `glfwInitHint(GLFW_PLATFORM, GLFW_PLATFORM_NULL);`

Don't only write `export DISPLAY=:0` on a machine without a screen. The message then
changes to `Failed to open display :0`.
