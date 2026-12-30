---
title: SDL finds no screen to open a window on
match:
  - 'No available video device *(?:$|[^\w ])'
  - '(?:SDL|pygame).*: (?:[\w,]+,)?(?:x11|wayland|kmsdrm|windows|cocoa) not available'
example:
  - 'SDL_Init failed: No available video device'
  - 'pygame.error: x11 not available'
links:
  - https://wiki.libsdl.org/SDL2/FAQUsingSDL
  - https://wiki.libsdl.org/SDL3/SDL_HINT_VIDEO_DRIVER
---

## Cause
SDL tried its ways to open a window, and none works here. Often there is no screen: over
SSH, in Docker, on a server or in CI.

## Fix
1. If the message says `x11 not available` or a similar name, SDL only tried this one. The
   name comes from a variable. Remove it, and SDL chooses by itself:
   `unset SDL_VIDEODRIVER SDL_VIDEO_DRIVER`
2. In Docker, on a server or in CI, use a screen that only exists in memory:
   ```sh
   sudo apt install xvfb
   xvfb-run -a ./game
   ```
3. For tests that don't need to show anything, use the `dummy` driver:
   `SDL_VIDEODRIVER=dummy python game.py`
   It draws nothing, and it has no OpenGL. For OpenGL, use `xvfb-run`.
4. Over SSH, `-X` shows the window on your own computer: `ssh -X user@server`
   Your computer needs an X server for that. Linux desktops have one.
5. If there is a screen, and you built SDL yourself, SDL may not know X11 and Wayland.
   Install their packages, then run CMake in a new, empty folder and build SDL again:
   ```sh
   sudo apt install libx11-dev libxext-dev libxrandr-dev libxcursor-dev libxfixes-dev \
     libxi-dev libxss-dev libxtst-dev libwayland-dev libxkbcommon-dev libegl1-mesa-dev
   ```
