---
title: Rust doesn't know this name here
match: 'error\[E0425\]: cannot find (?:value|function)'
example:
  - 'error[E0425]: cannot find value `total` in this scope'
  - 'error[E0425]: cannot find function `add` in this scope'
links:
  - https://doc.rust-lang.org/error_codes/E0425.html
  - https://doc.rust-lang.org/book/ch04-01-what-is-ownership.html#variable-scope
---

## Cause
Your code uses the name in the message, but at this place there is no variable or function
with this name.

## Fix
1. Check the spelling. Rust often shows a similar name below.
2. A variable made inside `{ }` only exists there. Make it before the `{`:
   ```rust
   let mut total = 0;
   for price in prices {
       total += price;
   }
   println!("{total}");
   ```
3. If it's a function from another file, import it: `use crate::math::add;`
   In that file, `pub` must stand before `fn`.
4. Inside of `impl`, a function of the same type needs `Self::add()`, and a value of the
   object needs `self.total`.
5. A function doesn't see the variables of the one that calls it. Pass them in.
6. If you meant a text, the quotes are missing: `"total"`

The line `use the . operator to call the method` in the help is only a guess, and mostly
isn't what you want.
