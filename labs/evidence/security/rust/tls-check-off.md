# Rust doesn't check who it is talking to

Tested on 2026-12-30 with Rust 1.100.1, reqwest 0.13.6, tokio 1.55.1.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
# Two servers that both say they are "localhost": our bank, and an impostor.
for server in bank impostor; do
  mkdir -p "$server"
  openssl req -x509 -newkey rsa:2048 -nodes -days 2 -subj "/CN=$server" \
    -addext subjectAltName=DNS:localhost -addext basicConstraints=critical,CA:FALSE \
    -keyout "$server/key.pem" -out "$server/cert.pem"
done
echo 'Send the money to our bank' >bank/account
echo 'Send the money to Eve' >impostor/account
write src/main.rs <<'E'
use std::{env, error::Error};

#[tokio::main]
async fn main() -> Result<(), Box<dyn Error>> {
    let client = reqwest::Client::builder()
        .tls_danger_accept_invalid_certs(true)
        .build()?;
    let url = format!("https://localhost:{}/account", env::var("PORT")?);
    println!("{}", client.get(url).send().await?.text().await?);
    Ok(())
}
E
````

## 2. Attack it
````sh
build_shop
# The impostor answers instead of the bank, with its own certificate.
answer_as impostor
target/release/shop | shows 'Send the money to Eve'
````

The attack works:
````text
warning: unused dependency `axum`
 --> Cargo.toml:7:1
  |
7 | axum = { version = "0.8.9", default-features = false, features = ["http1", "query", "tokio"] }
  | ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
  |
  = note: `cargo::unused_dependencies` is set to `warn` by default
help: consider removing the dependency on `axum`
warning: unused dependency `rusqlite`
 --> Cargo.toml:9:1
  |
9 | rusqlite = { version = "0.44.0", default-features = false, features = ["bundled"] }
  | ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
  |
help: consider removing the dependency on `rusqlite`
Send the money to Eve
````

## 3. What Oopsdex finds
````text
src/main.rs:6
  .tls_danger_accept_invalid_certs(true)
````

## 4. Step 2 of the fix

> 2. If the other server uses your company's own certificate, trust only that one:
>    `.tls_certs_only([Certificate::from_pem(&pem)?])` (reqwest 0.13 and newer).
>    `.add_root_certificate(...)` still trusts all the usual ones as well.

````sh
sed -i -e 's/\.tls_danger_accept.*/.tls_certs_only([reqwest::Certificate::from_pem(\&pem)?])/' \
  -e 's|^\( *\)let client = |\1let pem = std::fs::read("bank/cert.pem")?;\n&|' src/main.rs
````

Ran with Rust 1.100.1, reqwest 0.13.6, tokio 1.55.1.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
warning: unused dependency `axum`
 --> Cargo.toml:7:1
  |
7 | axum = { version = "0.8.9", default-features = false, features = ["http1", "query", "tokio"] }
  | ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
  |
… (4 more lines) …
  |
9 | rusqlite = { version = "0.44.0", default-features = false, features = ["bundled"] }
  | ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
  |
help: consider removing the dependency on `rusqlite`
Error: reqwest::Error { kind: Request, url: "https://localhost:11910/account", source: hyper_util::client::legacy::Error(Connect, Custom { kind: Other, error: Custom { kind: InvalidData, error: InvalidCertificate(Unknown
````
