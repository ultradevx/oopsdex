---
title: Haskell doesn't know a name
match:
  - '(Variable|Data constructor) not in scope:'
  - 'Not in scope: ([‘`]|type constructor or class|data constructor|type variable)'
example:
  - 'Variable not in scope: lenght :: [a0] -> a1'
  - 'Data constructor not in scope: Green'
  - 'Not in scope: type constructor or class ‘Colour’'
  - 'Not in scope: ‘Map.lookupp’'
links:
  - https://errors.haskell.org/messages/GHC-88464/
  - https://www.haskell.org/onlinereport/haskell2010/haskellch5.html
---

## Cause
The name doesn't exist here: it has a typo, or it comes from a module that isn't imported.
For example, `sort` and `toUpper` aren't in the `Prelude`, so they need an import.

## Fix
1. Check the spelling. GHC often shows the right name after "Perhaps".
2. Import the module that has the name:
   ```haskell
   import Data.Char (toUpper)
   import Data.List (sort)
   ```
3. If the module is imported with `import qualified Data.Map as Map`, write `Map.lookup`
   and not only `lookup`.

If you don't know the module, search for the name on https://hoogle.haskell.org.
