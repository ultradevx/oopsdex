---
title: An OCaml match doesn't cover every case
match: 'this pattern-matching is not exhaustive'
example:
  - 'Warning 8 [partial-match]: this pattern-matching is not exhaustive.'
  - 'Error (warning 8 [partial-match]): this pattern-matching is not exhaustive.'
links: https://ocaml.org/docs/basic-data-types
---

## Cause
A `match` or `function` has no line for one of the possible values. The lines below the
message show an example. If that value comes in, the program stops with `Match_failure`.

## Fix
Add the case that the message shows, here `Blue`:

```ocaml
match color with
| Red -> "red"
| Green -> "green"
| Blue -> "blue"
```

`| _ -> ...` covers everything else, but then OCaml can't warn you when you add a new
value to the type later. Don't turn off the warning: it finds real bugs.
