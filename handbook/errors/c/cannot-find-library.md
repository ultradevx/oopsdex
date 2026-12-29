---
title: The linker can't find this library
match: 'ld: cannot find -l\S+'
example:
  - '/usr/bin/ld: cannot find -lssl: No such file or directory'
  - '/usr/bin/ld: cannot find -lcurl'
links:
  - https://gcc.gnu.org/onlinedocs/gcc/Link-Options.html
  - https://packages.ubuntu.com/
---

## Cause
Your code is fine. But at the end, the linker wants the library in the message, and there
is no file for it. `-lssl` means a file with the name `libssl.so` or `libssl.a`.

## Fix
1. Install the package for programmers. On Ubuntu and Debian, its name ends with `-dev`,
   and on Fedora with `-devel`:
   - `-lssl` and `-lcrypto`: `sudo apt install libssl-dev`
   - `-lcurl`: `sudo apt install libcurl4-openssl-dev`
   - `-lz`: `sudo apt install zlib1g-dev`
2. Don't know the name? Search for the file:
   `sudo apt install apt-file && sudo apt-file update && apt-file search libssl.so`
3. The program alone isn't enough. Only the `-dev` package has the file `libssl.so`. The
   normal one has `libssl.so.3`, and the linker doesn't look for that.
4. If it's your own library, say in which folder it is: `gcc main.c -L./lib -lshop`
   The file must be called `libshop.a` or `libshop.so`, and `lib` isn't part of `-lshop`.
5. If you build for 32 bits with `-m32`, you need the 32-bit version of the library, like
   `libssl-dev:i386`.
