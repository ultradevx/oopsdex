---
title: F# can't read this line
match: 'FS0010: (?:Unexpected |Incomplete structured construct)'
example:
  - 'Program.fs(1,21): error FS0010: Unexpected symbol '')'' in implementation file'
  - 'Program.fs(3,1): error FS0010: Incomplete structured construct at or before this point in expression. Expected '']'' or other token.'
links:
  - https://learn.microsoft.com/en-us/dotnet/fsharp/style-guide/formatting
  - https://learn.microsoft.com/en-us/dotnet/fsharp/language-reference/keyword-reference
---

## Cause
There is a sign or a word that can't stand at this place. The numbers after the file name
are the line and the column. The mistake is there, or in the line before.

## Fix
1. Count the brackets. Each `(`, `[` and `{` needs its partner. If it says `Expected ']'`,
   this one is missing.
2. Look at the spaces at the start of the line. Lines of one block must start at the same
   column:
   ```fsharp
   let f x =
       let y = x + 1
       y
   ```
3. If it says `infix operator`, a `match` may have `=>`. F# needs `->`: `| 1 -> "one"`
4. If it's a `{` after a function, F# has no such blocks. Write `=`, and the code below it
   with more spaces in front.
5. If it says `keyword 'type'`, you may have used a word of F# as a name. Use another
   name. If it says `keyword 'let'`, look at the spaces again.
