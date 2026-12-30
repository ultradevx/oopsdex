---
title: Rust can't find what you import with use
match: 'error\[E0432\]: unresolved import `'
example:
  - 'error[E0432]: unresolved import `serde_json`'
  - 'error[E0432]: unresolved import `crate::a::Nope`'
links:
  - https://doc.rust-lang.org/error_codes/E0432.html
  - https://doc.rust-lang.org/book/ch07-04-bringing-paths-into-scope-with-the-use-keyword.html
---

## Cause
There is a line with `use`, but nothing with this name. Either the library isn't in your
project, or the path in your own code is wrong.

## Fix
1. If it's a library, add it: `cargo add serde_json`
   A `-` in its name becomes `_` in the code. `tokio-util` is `tokio_util` after `use`.
2. If the library is there, a part of it may be switched off. Its docs say
   "Available on crate feature ..." next to the name. Add this feature:
   `cargo add tokio --features full`
3. If it's your own file, like `src/cart.rs`, Rust doesn't read it by itself. Write
   `mod cart;` in `src/main.rs` or `src/lib.rs`, and then:
   `use crate::cart::Cart;`
4. If it says `no Cart in cart`, check the spelling, or if it's really in this file.
5. If `src/main.rs` wants something from `src/lib.rs`, don't write `crate::`. Use the name
   from `Cargo.toml`: `use shop::Cart;`
6. In a big project with several `Cargo.toml` files, add it in the right one:
   `cargo add serde_json -p shop`
