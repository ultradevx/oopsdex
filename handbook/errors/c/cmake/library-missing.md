---
title: CMake can't find OpenSSL
match: 'Could NOT find OpenSSL'
example: 'Could NOT find OpenSSL, try to set the path to OpenSSL root folder in the system variable OPENSSL_ROOT_DIR (missing: OPENSSL_CRYPTO_LIBRARY OPENSSL_INCLUDE_DIR)'
links:
  - https://cmake.org/cmake/help/latest/module/FindOpenSSL.html
  - https://docs.openssl.org/master/
---

## Cause
The project needs OpenSSL for safe connections. CMake didn't find the files to build with
it.
The program `openssl` may be there, but it isn't enough.

## Fix
1. Install these files:
   - Ubuntu and Debian: `sudo apt install libssl-dev`
   - Fedora: `sudo dnf install openssl-devel`
   - Alpine: `apk add openssl-dev`
   - Mac: `brew install openssl@3`
   - Windows with vcpkg: `vcpkg install openssl`
2. Run CMake again. If it says the same, let it forget the old answer:
   `cmake --fresh -S . -B build`
3. On a Mac, CMake may not look where Homebrew puts it. Tell it:
   `cmake -S . -B build -DOPENSSL_ROOT_DIR=$(brew --prefix openssl@3)`
4. If it's in another folder, set `OPENSSL_ROOT_DIR` to the one that has `include` and
   `lib` in it.
5. If it says `found unsuitable version`, OpenSSL is there, but too old or too new for
   this project. Look in its README which one it needs.

Don't download a single `.dll` or `.so` file from a website for this. Nobody knows what is
in it, and OpenSSL protects your passwords.
