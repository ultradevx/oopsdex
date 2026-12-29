---
title: Rust can't find OpenSSL on your computer
match: 'Could not find directory of OpenSSL installation'
example: 'Could not find directory of OpenSSL installation, and this `-sys` crate cannot proceed without this knowledge.'
links:
  - https://docs.rs/openssl/latest/openssl/#building
  - https://docs.rs/reqwest/latest/reqwest/tls/index.html
---

## Cause
One of your libraries uses OpenSSL for safe connections. OpenSSL is written in C, and the
files to build with it aren't on your computer. The program `openssl` alone isn't enough.

## Fix
1. Install these files:
   - Ubuntu and Debian: `sudo apt install libssl-dev pkg-config`
   - Fedora: `sudo dnf install openssl-devel pkgconf`
   - Alpine: `apk add openssl-dev pkgconf musl-dev`
   - Mac: `brew install openssl@3 pkgconf`
2. Run `cargo build` again.
3. Or do without OpenSSL. See which library wants it:
   `cargo tree -i openssl-sys`
   Many can use `rustls` instead, which is written in Rust. `reqwest` does this by itself
   since version 0.13. For version 0.12, write in `Cargo.toml`:
   ```toml
   reqwest = { version = "0.12", default-features = false, features = ["rustls-tls"] }
   ```
   This is also the easiest way on Windows, and when you build for another system.
4. In Docker, install the files in the image that builds. The small image that runs the
   program needs `libssl3`.
5. If OpenSSL is in an unusual place, set `OPENSSL_DIR` to its folder.
