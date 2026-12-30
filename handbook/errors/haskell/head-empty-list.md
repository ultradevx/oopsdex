---
title: A Haskell function got an empty list
match: 'Prelude\.\w+: empty list'
example:
  - 'head: Prelude.head: empty list'
  - 'Prelude.maximum: empty list'
links:
  - https://hackage.haskell.org/package/base/docs/Data-List.html
  - https://hackage.haskell.org/package/base/docs/Data-Maybe.html
---

## Cause
`head` got the empty list `[]`, so there is no first element. `tail`, `last`, `init`,
`maximum` and `minimum` stop the program in the same way.

## Fix
Newer GHC versions show the place in your code, like `head, called at Main.hs:4:13`.
Say there what happens for an empty list:

```haskell
greet :: [String] -> String
greet names =
  case names of
    [] -> "Nobody is here"
    (first : _) -> "Hello " ++ first
```

`listToMaybe` from `Data.Maybe` is a safe `head`: it returns `Nothing` for an empty list.
`uncons` from `Data.List` is similar, and also gives you the rest of the list.
