---
title: OCaml can't find a module
match: 'Error: Unbound module '
example:
  - 'Error: Unbound module Yojson'
  - 'Error: Unbound module "Yojson"'
links:
  - https://ocaml.org/docs/managing-dependencies
  - https://dune.readthedocs.io/en/stable/
---

## Cause
The module's library isn't installed, or your `dune` file doesn't list it. You need both.
It can also be a typo. Then OCaml often shows the right name after "Did you mean".

## Fix
1. Install the library, here `yojson`: `opam install yojson`. If opam then asks you to
   run `eval $(opam env)`, do that too.
2. Add it to `libraries` in the `dune` file next to your code:
   ```dune
   (executable
    (name main)
    (libraries yojson))
   ```
3. Build again: `dune build`

A library of your own project goes into `libraries` too, with the name from its own `dune`
file.

Without dune, name the library for the compiler:
`ocamlfind ocamlopt -package yojson -linkpkg main.ml -o main`
