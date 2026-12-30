---
title: Haskell can't print this value (no Show instance)
match: '(No instance for|Could not deduce) [(‘`]Show\b'
example:
  - 'No instance for (Show Color) arising from a use of ‘print’'
  - 'No instance for (Show ([a0] -> [a0]))'
  - 'No instance for ‘Show Color’ arising from a use of ‘print’'
  - 'Could not deduce (Show a) arising from a use of ‘show’'
links:
  - https://errors.haskell.org/messages/GHC-39999/
  - https://www.haskell.org/onlinereport/haskell2010/haskellch11.html
---

## Cause
`print` and `show` only work for types with a `Show` instance. Your own types don't have
one until you ask for it, and functions never have one.

## Fix
1. For your own type, add `deriving (Show)`:
   ```haskell
   data Color = Red | Green
     deriving (Show)
   ```
2. If the type in the message has an arrow `->`, you print a function. It usually misses
   an argument: `print (take 2 [1, 2, 3])` and not `print (take 2)`.
3. If the message names a type variable, like `Show a`, add it to the function's type:
   ```haskell
   display :: Show a => a -> String
   display x = "Value: " ++ show x
   ```
