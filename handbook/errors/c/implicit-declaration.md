---
title: C doesn't know this function yet
match: 'implicit declaration of function [`‘'']\w+'
example:
  - 'main.c:5:3: error: implicit declaration of function ''getline'''
  - 'main.c:5:3: warning: implicit declaration of function ‘getline’ [-Wimplicit-function-declaration]'
links:
  - https://gcc.gnu.org/gcc-14/porting_to.html
  - https://man7.org/linux/man-pages/man7/feature_test_macros.7.html
---

## Cause
You call a function, and the compiler hasn't seen it before. It doesn't know which values
it takes. Older compilers only warned and guessed. Since GCC 14, it's an error.

## Fix
1. If it's a function of C, the `#include` is missing. Ask for its page, like
   `man 3 getline`. It's at the top. Common ones are:
   - `printf`: `#include <stdio.h>`
   - `malloc`, `exit`, `atoi`: `#include <stdlib.h>`
   - `strlen`, `strcpy`: `#include <string.h>`
2. If the `#include` is there, look at how you build. With `-std=c99` or `-std=c11`, the
   compiler hides functions like `getline` and `strdup`. Use `-std=gnu11`, or write this
   as the very first line of the file:
   `#define _POSIX_C_SOURCE 200809L`
3. If it's your own function, it stands further down. Move it up, or write its first line
   with a `;` at the top: `int add(int a, int b);`
   If it's in another file, put this line in a `.h` file, and include that.
4. Check the spelling.

Don't switch the message off with `-Wno-implicit-function-declaration`. The compiler then
guesses that the function gives back an `int`. For a pointer, that can crash the program.
