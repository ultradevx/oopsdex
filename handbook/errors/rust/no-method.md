---
title: This type doesn't have the method
match: 'error\[E0599\]: no method named `'
example: 'error[E0599]: no method named `read_to_string` found for struct `File` in the current scope'
links:
  - https://doc.rust-lang.org/error_codes/E0599.html
  - https://doc.rust-lang.org/book/ch10-02-traits.html
---

## Cause
You call the method in the message, but this type doesn't have it. Or it has it, but from
a trait that you didn't import.

## Fix
1. Read the `help:` below. If it says `trait ... is implemented but not in scope`, copy
   the line with `use` to the top of your file:
   `use std::io::Read;`
   It's the same with `Write` for `write_all`, and with many libraries.
2. If it says `there is a method ... with a similar name`, it's a typo.
3. If the type in the message is `Option` or `Result`, the value is still packed in it.
   Take it out first, with `?`, `match` or `if let`:
   ```rust
   if let Some(user) = find_user(5) {
       user.greet();
   }
   ```
4. If it's your own type, write the method inside `impl User { ... }`. It needs `&self`.
   Without it, call it as `User::new()`, not with a dot.
5. If it says `the method exists ... but its trait bounds were not satisfied`, the type
   inside is missing something, often `#[derive(Clone)]` or `#[derive(Debug)]`.
6. If the docs show the method, your version may be older. Compare it in `Cargo.toml`.
