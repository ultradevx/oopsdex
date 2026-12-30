---
title: Fortran reads more data than there is
match: 'Fortran runtime error: End of file'
example: 'Fortran runtime error: End of file'
links: https://fortran-lang.org/learn/best_practices/file_io/
---

## Cause
A `read` wants another value, but the file, the input or the text has no more. The line
above the error shows which `read` it is, and the name of the file.

## Fix
If you don't know how many lines there are, stop at the end with `iostat`:

```fortran
do
  read (10, *, iostat=status) n
  if (status < 0) exit
  if (status > 0) error stop "This line isn't a number"
  print *, n
end do
```

`status` is an `integer`. It is below 0 at the end of the file, and above 0 for a real
error, so check both.

If the program wrote the file itself, go back to its first line before you read it:
`rewind (10)`

If the data should be there, look at the file: it may be empty or too short, or a line
has fewer values than the `read` asks for. Then `read` goes on in the next line.
