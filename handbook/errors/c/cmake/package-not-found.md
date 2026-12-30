---
title: CMake can't find this package
match:
  - 'By not providing "Find[^"]+\.cmake"'
  - 'Could not find a package configuration file provided by "'
example:
  - 'By not providing "FindQt6.cmake" in CMAKE_MODULE_PATH this project has asked CMake to find a package configuration file provided by "Qt6"'
  - 'Could not find a package configuration file provided by "Qt6" with any of the following names:'
links:
  - https://cmake.org/cmake/help/latest/command/find_package.html
  - https://cmake.org/cmake/help/latest/guide/using-dependencies/index.html
---

## Cause
`CMakeLists.txt` has a line like `find_package(Qt6 REQUIRED)`. CMake looked for the file
`Qt6Config.cmake`, which comes with the library, and didn't find it.

## Fix
1. Install the library with its files for programmers. On Ubuntu and Debian, the name ends
   with `-dev`, like `qt6-base-dev`. To find the right one:
   `sudo apt install apt-file && sudo apt-file update && apt-file search Qt6Config.cmake`
2. If it's installed in an unusual place, tell CMake where. This is the folder that has
   `lib` and `include` in it:
   `cmake -S . -B build -DCMAKE_PREFIX_PATH=/home/ana/Qt/6.8.0/gcc_64`
   You don't need to write a `FindQt6.cmake`, even if the message sounds like it.
3. If you use vcpkg, CMake must know it:
   `-DCMAKE_TOOLCHAIN_FILE=/path/to/vcpkg/scripts/buildsystems/vcpkg.cmake`
4. Compare the name. Big and small letters count, and `Qt5` isn't `Qt6`.
5. If it still says the same after that, CMake remembers the old answer. Start fresh:
   `cmake --fresh -S . -B build`
