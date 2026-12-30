---
title: C++ doesn't know this name here
match: 'error: [`‘'']\w+[’''] was not declared in this scope'
example:
  - 'main.cpp:4:3: error: ''cout'' was not declared in this scope'
  - 'main.cpp:2:13: error: ‘cout’ was not declared in this scope; did you mean ‘std::cout’?'
links:
  - https://en.cppreference.com/w/cpp/language/scope
  - https://en.cppreference.com/w/cpp/header
---

## Cause
Your code uses the name in the message, but the compiler hasn't seen it at this place.

## Fix
1. For `cout`, `cin`, `endl`, `string` or `vector`, two things are needed. The `#include`
   at the top, and `std::` in front:
   ```cpp
   #include <iostream>

   int main() {
       std::cout << "Hello" << std::endl;
   }
   ```
   `string` needs `#include <string>`, and `vector` needs `#include <vector>`.
2. Check the spelling. `Total` and `total` are two different names.
3. A variable made inside `{ }` only exists there. This is also true for the `i` in
   `for (int i = 0; ...)`. Make it before the loop if you need it after.
4. If it's your own function, it stands further down. Move it up, or write its first line
   with a `;` at the top: `int add(int a, int b);`
5. If there are many errors, fix the first one, and build again. The others often come
   from it.

`using namespace std;` works too, but don't write it into a `.h` file. Every file that
includes it then gets all these names.
