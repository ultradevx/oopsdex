# Rust runs a command through a shell

Tested on 2026-12-30 with Rust 1.100.1, axum 0.8.9, tokio 1.55.1.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
echo 'Our opening hours' >hours.txt
echo 'PASSWORD=only-for-the-owner' >secret.txt
write src/main.rs <<'E'
use axum::{extract::Query, routing::get, Router};
use std::{collections::HashMap, env, error::Error, process::Command};

async fn size(Query(query): Query<HashMap<String, String>>) -> String {
    let file = &query["file"];
    let out = Command::new("sh").arg("-c").arg(format!("wc -c {file}")).output();
    String::from_utf8_lossy(&out.unwrap().stdout).into_owned()
}

#[tokio::main]
async fn main() -> Result<(), Box<dyn Error>> {
    let app = Router::new().route("/size", get(size));
    let listener = tokio::net::TcpListener::bind(format!("127.0.0.1:{}", env::var("PORT")?)).await?;
    Ok(axum::serve(listener, app).await?)
}
E
````

## 2. Attack it
````sh
start_shop
# Ask for: hours.txt; cat secret.txt
page '/size?file=hours.txt;+cat+secret.txt' -i | shows only-for-the-owner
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
HTTP/1.1 200 OK
content-type: text/plain; charset=utf-8
content-length: 41
date: Wed, 30 Dec 2026 22:23:34 GMT
18 hours.txt
PASSWORD=only-for-the-owner
````

## 3. What Oopsdex finds
````text
src/main.rs:6
  let out = Command::new("sh").arg("-c").arg(format!("wc -c {file}")).output();
````

## 4. Step 1 of the fix

> 1. Start the program directly, with each part as its own argument:
>    `Command::new("ping").args(["-c", "1", &host])`

````sh
sed -i 's/Command::new(.*/Command::new("wc").args(["-c", file]).output();/' src/main.rs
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
… (7 more lines) …
  |
help: consider removing the dependency on `rusqlite`
HTTP/1.1 200 OK
content-type: text/plain; charset=utf-8
content-length: 0
date: Wed, 30 Dec 2026 22:23:36 GMT
````
