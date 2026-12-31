---
title: An OCaml search found nothing (Not_found)
match: '(Fatal error: exception|Exception:) Not_found\b'
example:
  - 'Exception: Not_found.'
  - 'Fatal error: exception Not_found'
links:
  - https://ocaml.org/docs/error-handling
  - https://ocaml.org/docs/hash-tables
---

## Cause
A function like `List.assoc`, `List.find`, `Hashtbl.find` or `Sys.getenv` looked for
something that isn't there. The message doesn't say which one it was.

## Fix
Use the version that ends with `_opt`, and handle both cases:

```ocaml
match List.assoc_opt "bob" ages with
| Some age -> print_int age
| None -> print_endline "bob isn't in the list"
```

To find the place, run the program with `OCAMLRUNPARAM=b dune exec ./main.exe`. It then
prints the line of the call. Without dune, compile with `-g` first, and then run
`OCAMLRUNPARAM=b ./main`.
