---
title: Haskell can't find a module
match: 'Could not (find|load) module [‘`][A-Z]'
example:
  - 'Could not find module ‘Data.List.Split’'
  - 'Could not load module ‘Data.Text’'
links:
  - https://cabal.readthedocs.io/en/stable/cabal-package-description-file.html
  - https://hackage.haskell.org/
---

## Cause
The module is in a package that your project doesn't list as a dependency, or its name has
a typo. For a module of your own, the compiler looks in the wrong folder.

## Fix
1. Find the package: search for the module on https://hoogle.haskell.org. The package can
   have another name: `Data.Text` is in `text`, `Data.Map` is in `containers`, and
   `Data.List.Split` is in `split`.
2. Add it at the end of `build-depends` in your `.cabal` file:
   ```cabal
   build-depends:    base, split
   ```
   If the project has a `package.yaml` (Stack), add it to `dependencies` there instead.
3. Build again: `cabal build` or `stack build`. This also downloads the package. If Cabal
   doesn't know the package, run `cabal update` first.

For your own module `src/Shop.hs`, add its folder and its name to the `.cabal` file. Keep
the folder of `Main.hs`, here `app`:

```cabal
hs-source-dirs:   app, src
other-modules:    Shop
```
