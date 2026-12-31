# A Rust variable is put directly into an SQL query

Tested on 2026-12-30 with Rust 1.100.1, axum 0.8.9, rusqlite 0.44.0, tokio 1.55.1.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
write src/main.rs <<'E'
use axum::{extract::Query, routing::get, Router};
use rusqlite::Connection;
use std::{collections::HashMap, env, error::Error};

async fn users(Query(query): Query<HashMap<String, String>>) -> String {
    find_mail(&query["name"]).unwrap_or_else(|error| error.to_string())
}

fn find_mail(name: &str) -> rusqlite::Result<String> {
    let db = Connection::open("shop.db")?;
    let mut users = db.prepare(&format!("SELECT mail FROM users WHERE name = '{name}'"))?;
    let mails: Result<Vec<String>, _> = users.query_map([], |user| user.get(0))?.collect();
    Ok(mails?.join("\n"))
}

#[tokio::main]
async fn main() -> Result<(), Box<dyn Error>> {
    Connection::open("shop.db")?.execute_batch(
        "DROP TABLE IF EXISTS users;
         CREATE TABLE users (name TEXT, mail TEXT);
         INSERT INTO users VALUES ('Ana', 'ana@example.com'), ('Boss', 'secret-boss@example.com');",
    )?;
    let app = Router::new().route("/users", get(users));
    let listener = tokio::net::TcpListener::bind(format!("127.0.0.1:{}", env::var("PORT")?)).await?;
    Ok(axum::serve(listener, app).await?)
}
E
````

## 2. Attack it
````sh
start_shop
# Search for: x' or '1'='1
page "/users?name=x'+or+'1'='1" -i | shows secret-boss@example.com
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
HTTP/1.1 200 OK
content-type: text/plain; charset=utf-8
content-length: 39
date: Wed, 30 Dec 2026 22:23:40 GMT
ana@example.com
secret-boss@example.com
````

## 3. What Oopsdex finds
````text
src/main.rs:11
  let mut users = db.prepare(&format!("SELECT mail FROM users WHERE name = '{name}'"))?;
````

## 4. Step 2 of the fix

> 2. In rusqlite: `conn.execute("... WHERE id = ?1", [id])`

````sh
sed -i -e "s/prepare(.*/prepare(\"SELECT mail FROM users WHERE name = ?1\")?;/" \
  -e 's/query_map(\[\]/query_map([name]/' src/main.rs
````

Ran with Rust 1.100.1, axum 0.8.9, rusqlite 0.44.0, tokio 1.55.1.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
warning: unused dependency `reqwest`
 --> Cargo.toml:8:1
  |
8 | reqwest = { version = "0.13.6", default-features = false, features = ["rustls"] }
  | ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
  |
  = note: `cargo::unused_dependencies` is set to `warn` by default
help: consider removing the dependency on `reqwest`
HTTP/1.1 200 OK
content-type: text/plain; charset=utf-8
content-length: 0
date: Wed, 30 Dec 2026 22:23:43 GMT
````
