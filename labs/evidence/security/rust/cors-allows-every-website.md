# Every website may use this Rust API from a browser

Tested on 2026-12-30 with Rust 1.100.1, axum 0.8.9, tokio 1.55.1, tower-http 0.7.1.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
write src/main.rs <<'E'
use axum::{routing::get, Router};
use std::{env, error::Error};
use tower_http::cors::CorsLayer;

#[tokio::main]
async fn main() -> Result<(), Box<dyn Error>> {
    let app = Router::new()
        .route("/orders", get(|| async { "Ana ordered 3 lamps" }))
        .layer(CorsLayer::permissive());
    let listener = tokio::net::TcpListener::bind(format!("127.0.0.1:{}", env::var("PORT")?)).await?;
    Ok(axum::serve(listener, app).await?)
}
E
````

## 2. Attack it
````sh
start_shop
read_from https://evil.example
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
access-control-expose-headers: *
access-control-allow-origin: *
content-length: 19
date: Wed, 30 Dec 2026 22:23:28 GMT
Ana ordered 3 lamps
````

## 3. What Oopsdex finds
````text
src/main.rs:9
  .layer(CorsLayer::permissive());
````

## 4. Step 1 of the fix

> 1. Allow only your own website:
>    ```rust
>    let origin = "https://example.com".parse::<HeaderValue>()?;
>    CorsLayer::new().allow_origin(origin)
>    ```

````sh
# Allow only our own website.
sed -i -e 's/CorsLayer::permissive()/CorsLayer::new().allow_origin(origin)/' \
  -e 's|^\( *\)let app = |\1let origin = "https://example.com".parse::<axum::http::HeaderValue>()?;\n&|' src/main.rs
````

Ran with Rust 1.100.1, axum 0.8.9, tokio 1.55.1, tower-http 0.7.1.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
warning: unused dependency `reqwest`
 --> Cargo.toml:8:1
  |
8 | reqwest = { version = "0.13.6", default-features = false, features = ["rustls"] }
  | ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
  |
… (9 more lines) …
HTTP/1.1 200 OK
content-type: text/plain; charset=utf-8
access-control-allow-origin: https://example.com
content-length: 19
date: Wed, 30 Dec 2026 22:23:31 GMT
Ana ordered 3 lamps
````
