---
title: An OCaml expression has another type than expected
match: 'but an expression was expected of type'
example:
  - 'Error: This expression has type string but an expression was expected of type'
  - 'Error: The constant "5" has type "int" but an expression was expected of type'
links:
  - https://ocaml.org/docs/common-errors
  - https://ocaml.org/docs/basic-data-types
---

## Cause
The first type is what your code gives, the second one is what this place needs. OCaml
never converts a value by itself, not even `int` to `float`.

## Fix
Convert the value at the place that the message shows:

```ocaml
let next = int_of_string "41" + 1
let text = "age: " ^ string_of_int 5
let half = float_of_int 3 /. 2.
```

- Calculations with `float` need their own operators: `+.`, `-.`, `*.` and `/.`
- `int_of_string` fails if the text isn't a number. `int_of_string_opt` returns `None`.
- If the type has an arrow `->`, a function misses an argument.
- If the message ends with "no else branch", the `if` needs an `else` with a value too.
