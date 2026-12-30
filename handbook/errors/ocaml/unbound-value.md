---
title: OCaml doesn't know a value or function
match: 'Error: Unbound value '
example:
  - 'Error: Unbound value lenght'
  - 'Error: Unbound value "lenght"'
links:
  - https://ocaml.org/docs/values-and-functions
  - https://ocaml.org/docs/loops-recursion
---

## Cause
The name doesn't exist at this place. OCaml reads a file from top to bottom, so a function
can only use names that are defined above it, and not itself without `rec`.

## Fix
1. Check the spelling. After "Did you mean", OCaml often shows the right name.
2. If the function calls itself, write `let rec`:
   ```ocaml
   let rec fact n = if n <= 1 then 1 else n * fact (n - 1)
   ```
3. If the name is defined further down in the file, move its definition above this line.
4. If it belongs to a module, write the module's name first: `List.length [1; 2; 3]`
