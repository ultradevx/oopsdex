---
title: Julia can't find a package in this environment
match: 'ArgumentError: Package \S+ not found in current path'
example:
  - 'ERROR: ArgumentError: Package CSV not found in current path.'
  - 'ERROR: ArgumentError: Package Foo not found in current path, maybe you meant `import/using .Foo`.'
links:
  - https://docs.julialang.org/en/v1/manual/code-loading/
  - https://pkgdocs.julialang.org/v1/environments/
---

## Cause
Julia only loads packages of the active environment. The package was never added there,
its name has a typo, or the script runs without the environment of its project.

## Fix
1. Does the project have a file `Project.toml` with this package? Then start Julia with
   it: `julia --project main.jl`
   From another folder, give the path: `julia --project=app app/main.jl`
   If it then says "does not seem to be installed", run this once:
   `julia --project -e 'import Pkg; Pkg.instantiate()'`
2. Otherwise add the package once. For a new project, first start Julia in its folder with
   `julia --project=.`, and later run your script with `--project` too:
   ```julia
   import Pkg
   Pkg.add("CSV")
   ```
3. Is it your own file, like `Shop.jl`? Don't add it. Load it, and write a dot:
   ```julia
   include("Shop.jl")
   using .Shop
   ```
