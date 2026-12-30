---
title: F# code calls a value that isn't a function
match: 'FS(?:0003|3217): This (?:value|expression) is not a function and cannot be applied'
example:
  - 'Program.fs(2,13): error FS0003: This value is not a function and cannot be applied.'
  - 'Program.fs(2,9): error FS3217: This value is not a function and cannot be applied. Did you intend to access the indexer via ''xs[index]''?'
  - 'Program.fs(2,10): error FS3217: This expression is not a function and cannot be applied. Did you intend to access the indexer via ''expr[index]''?'
links: https://learn.microsoft.com/en-us/dotnet/fsharp/language-reference/compiler-messages/fs0003
---

## Cause
In F#, a space calls a function: `price (1 + 2)` means "call `price` with 3". But the
value in front isn't a function, or it got more arguments than it takes.

## Fix
1. If an operator is missing, add it: `price * (1 + 2)`
2. For an element of a list, write no space in front of the bracket: `xs[0]`, and not
   `xs [0]`. Before F# 6, it's `xs.[0]`.
3. Look at the spaces around a minus. `price -1` is a call, and `price - 1` is a
   calculation.
4. If it is a function, count the arguments. `double 1 2` fails if `double` takes one.
5. A function without arguments needs `()` when you make it, or it's only a value:
   ```fsharp
   let hello () = printfn "Hello"
   hello ()
   ```
