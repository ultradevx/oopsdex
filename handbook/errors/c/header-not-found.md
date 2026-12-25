---
title: The C or C++ compiler cannot find a header
match: 'fatal error: [^:\n]+\.(?:h|hh|hpp|hxx): No such file or directory'
example:
  - 'main.c:2:10: fatal error: openssl/ssl.h: No such file or directory'
  - 'main.cpp:2:10: fatal error: widget.h: No such file or directory'
links: https://gcc.gnu.org/onlinedocs/cpp/Search-Path.html
---

## Cause
The compiler looked for the file named in `#include` in its search directories.
You may have the library installed without its development headers, or your
project may keep its own headers in a directory the compiler skips.

## Fix
1. For a library header, install the development package. For `openssl/ssl.h`
   on Debian or Ubuntu, run `sudo apt update && sudo apt install libssl-dev`.
   Then run the build again.
2. For a project header, check the spelling and case of the file name. If
   `#include <widget.h>` refers to `include/widget.h`, run
   `gcc -Iinclude -c main.c` from the project root. For C++, use
   `g++ -Iinclude -c main.cpp`. Add the same `-Iinclude` flag to your build.
