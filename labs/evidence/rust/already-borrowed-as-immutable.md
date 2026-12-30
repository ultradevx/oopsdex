# Rust code changes a value that is still borrowed

Tested on 2026-12-30 with Rust 1.100.1.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write src/main.rs <<'E'
fn main() {
    let mut names = vec![String::from("Ana"), String::from("Ben")];
    let first = &names[0];
    names.push(String::from("Cem"));
    println!("The first is {first}");
    println!("There are {} names", names.len());
}
E
````

## 2. Run the app
````sh
build_shop
target/release/shop
````

It fails with the real error:
````text
error[E0502]: cannot borrow `names` as mutable because it is also borrowed as immutable
 --> src/main.rs:4:5
  |
3 |     let first = &names[0];
  |                  ----- immutable borrow occurs here
4 |     names.push(String::from("Cem"));
  |     ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^ mutable borrow occurs here
5 |     println!("The first is {first}");
  |                             ----- immutable borrow later used here
For more information about this error, try `rustc --explain E0502`.
error: could not compile `shop` (bin "shop") due to 1 previous error
warning: unused dependency `axum`
 --> Cargo.toml:7:1
… (8 more lines) …
  |
8 | reqwest = { version = "0.13.6", default-features = false, features = ["rustls"] }
  | ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
  |
help: consider removing the dependency on `reqwest`
warning: unused dependency `rusqlite`
 --> Cargo.toml:9:1
  |
9 | rusqlite = { version = "0.44.0", default-features = false, features = ["bundled"] }
  | ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
  |
help: consider removing the dependency on `rusqlite`
````

## 3. What Oopsdex says
````text
❌ Rust code changes a value that is still borrowed
   error[E0502]: cannot borrow `names` as mutable because it is also borrowed as immutable
````

## 4. Step 1 of the fix

> 1. Use the reference first, and change the value afterwards:
>    ```rust
>    let first = &names[0];
>    println!("{first}");
>    names.push(String::from("Cem"));
>    ```

````sh
write src/main.rs <<'E'
fn main() {
    let mut names = vec![String::from("Ana"), String::from("Ben")];
    let first = &names[0];
    println!("The first is {first}");
    names.push(String::from("Cem"));
    println!("There are {} names", names.len());
}
E
````

Ran with Rust 1.100.1.
The error is gone:
````text
warning: unused dependency `axum`
 --> Cargo.toml:7:1
  |
7 | axum = { version = "0.8.9", default-features = false, features = ["http1", "query", "tokio"] }
  | ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
  |
… (12 more lines) …
9 | rusqlite = { version = "0.44.0", default-features = false, features = ["bundled"] }
  | ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
  |
help: consider removing the dependency on `rusqlite`
The first is Ana
There are 3 names
````

## 5. Step 2 of the fix

> 2. If you need the old value after the change, copy it: `let first = names[0].clone();`

````sh
sed -i 's/&names\[0\]/names[0].clone()/' src/main.rs
````

Ran with Rust 1.100.1.
The error is gone:
````text
warning: unused dependency `axum`
 --> Cargo.toml:7:1
  |
7 | axum = { version = "0.8.9", default-features = false, features = ["http1", "query", "tokio"] }
  | ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
  |
… (12 more lines) …
9 | rusqlite = { version = "0.44.0", default-features = false, features = ["bundled"] }
  | ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
  |
help: consider removing the dependency on `rusqlite`
The first is Ana
There are 3 names
````
