---
title: Fortran can't find the file of a module (.mod)
match: '(Can.t|Cannot) open module file .+ for reading'
example:
  - 'Fatal Error: Cannot open module file ''mymod.mod'' for reading at (1): No such file or directory'
  - 'Fatal Error: Can''t open module file ''mymod.mod'' for reading at (1): No such file or directory'
links:
  - https://gcc.gnu.org/onlinedocs/gfortran/Directory-Options.html
  - https://fortran-lang.org/learn/quickstart/organising_code/
---

## Cause
`use mymod` needs the file `mymod.mod`. The compiler creates it when it compiles the
file with `module mymod`. That didn't happen yet, or the file is in another folder.

## Fix
1. Compile the file with the module first. The order of the files counts:
   ```sh
   gfortran mymod.f90 main.f90 -o app
   ```
2. If the `.mod` file is in another folder, here `mods`, name that folder with `-I`:
   ```sh
   gfortran -I mods main.f90 mods/mymod.o -o app
   ```
3. If the module belongs to a library, install its development package. Then use `-I`
   with the folder that has its `.mod` file.
4. Check the spelling after `use`. It is the name after `module`, not the name of the
   file.
