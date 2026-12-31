---
title: A Fortran array index is out of bounds
match: 'Index .-?\d+. of dimension \d+ of array .+ (above upper|below lower|outside of expected)'
example:
  - 'Fortran runtime error: Index ''11'' of dimension 1 of array ''a'' above upper bound of 10'
  - 'Fortran runtime error: Index ''0'' of dimension 1 of array ''a'' below lower bound of 1'
links:
  - https://fortran-lang.org/learn/quickstart/arrays_strings/
  - https://gcc.gnu.org/onlinedocs/gfortran/Code-Gen-Options.html
---

## Cause
The program uses an element that the array doesn't have, often because a loop runs too
far. In Fortran, the first index is 1 and not 0.

## Fix
The line above the error has the file and the line. Let the loop ask the array for its
size:

```fortran
do i = 1, size(a)
  a(i) = i
end do
```

If the array starts at another index, like `a(0:3)`, loop from `lbound(a, 1)` to
`ubound(a, 1)`.

Don't just remove `-fcheck=all` or `-fcheck=bounds` to get rid of the message. Without
it, the program silently reads and writes the wrong memory.
