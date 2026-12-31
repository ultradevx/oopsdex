# Rust code skips a safety check

Tested on 2026-12-30 with Rust 1.100.1, axum 0.8.9, tokio 1.55.1.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
write src/main.rs <<'E'
use axum::{extract::Query, routing::get, Router};
use std::{collections::HashMap, env, error::Error};

// The last one is only for the owner.
static NOTES: [&str; 4] = ["Open at 9", "Closed on Sunday", "Free coffee", "The safe code is 4711"];

async fn note(Query(query): Query<HashMap<String, usize>>) -> &'static str {
    let public = &NOTES[..3];
    let number = query["number"];
    unsafe { public.get_unchecked(number) }
}

#[tokio::main]
async fn main() -> Result<(), Box<dyn Error>> {
    let app = Router::new().route("/note", get(note));
    let listener = tokio::net::TcpListener::bind(format!("127.0.0.1:{}", env::var("PORT")?)).await?;
    Ok(axum::serve(listener, app).await?)
}
E
````

## 2. Attack it
````sh
start_shop
# There are 3 public notes: 0, 1 and 2. Number 3 is the memory after them.
page '/note?number=3' | shows 'The safe code is 4711'
````

The attack works:
````text
warning: unused dependency `reqwest`
 --> Cargo.toml:8:1
  |
8 | reqwest = { version = "0.13.6", default-features = false, features = ["rustls"] }
  | ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
  |
  = note: `cargo::unused_dependencies` is set to `warn` by default
help: consider removing the dependency on `reqwest`
warning: unused dependency `rusqlite`
 --> Cargo.toml:9:1
  |
9 | rusqlite = { version = "0.44.0", default-features = false, features = ["bundled"] }
  | ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
  |
help: consider removing the dependency on `rusqlite`
The safe code is 4711
````

## 3. What Oopsdex finds
````text
src/main.rs:10
  unsafe { public.get_unchecked(number) }
````

## 4. Step 1 of the fix

> 1. Use the version that checks, and handle the error: `items.get(index)`,
>    `String::from_utf8(bytes)?`

````sh
sed -i 's/unsafe { .* }/public.get(number).unwrap_or(\&"There is no such note")/' src/main.rs
````

Ran with Rust 1.100.1, axum 0.8.9, tokio 1.55.1.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
warning: unused dependency `reqwest`
 --> Cargo.toml:8:1
  |
8 | reqwest = { version = "0.13.6", default-features = false, features = ["rustls"] }
  | ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
  |
… (4 more lines) …
  |
9 | rusqlite = { version = "0.44.0", default-features = false, features = ["bundled"] }
  | ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
  |
help: consider removing the dependency on `rusqlite`
There is no such note
````
