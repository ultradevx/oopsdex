---
title: A Fortran variable or function isn't declared
match: '(Symbol|Function) .+ at \(1\) has no IMPLICIT type'
example:
  - 'Error: Symbol ''x'' at (1) has no IMPLICIT type'
  - 'Error: Symbol ‘totl’ at (1) has no IMPLICIT type; did you mean ‘total’?'
  - 'Error: Function ''square'' at (1) has no IMPLICIT type'
links:
  - https://fortran-lang.org/learn/quickstart/variables/
  - https://fortran-lang.org/learn/quickstart/organising_code/
---

## Cause
With `implicit none`, every name needs a declaration. This one has none, or it has a
typo.

## Fix
1. Check the spelling. gfortran often shows the right name after "did you mean".
2. Declare the variable at the top, below `implicit none`:
   ```fortran
   implicit none
   integer :: total
   real :: x
   ```
3. For a function from a module, add `use` with the module's name above `implicit none`:
   ```fortran
   program main
     use math, only: square
     implicit none
   ```

Keep `implicit none`. Without it, Fortran invents a new variable for every typo, and the
program calculates with wrong numbers.
