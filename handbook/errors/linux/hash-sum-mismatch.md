---
title: apt downloaded a file that isn't the right one
match:
  - 'Failed to fetch .+ Hash Sum mismatch'
  - 'File has unexpected size \(\d+ != \d+\)\. Mirror sync in progress'
example:
  - 'E: Failed to fetch http://packages.example.com/dists/stable/main/binary-amd64/Packages.gz  Hash Sum mismatch'
  - 'E: Failed to fetch http://packages.example.com/dists/stable/main/binary-amd64/Packages.gz  File has unexpected size (337 != 335). Mirror sync in progress? [IP: 127.0.0.1 80]'
links:
  - https://manpages.ubuntu.com/manpages/noble/man1/apt-transport-http.1.html
  - https://manpages.ubuntu.com/manpages/noble/man8/apt-secure.8.html
---

## Cause
The repository says which checksum each file must have, and the downloaded file has
another one. Often the server is being updated right now, or a proxy between you and the
server gives you an old file. `apt` doesn't use such a file.

## Fix
1. Wait a few minutes. Then delete the old lists and load them again:
   ```sh
   sudo rm -rf /var/lib/apt/lists/*
   sudo apt clean
   sudo apt update
   ```
2. In a company, or with a program like `apt-cacher-ng`, the proxy can have an old file.
   Ask it for a new one: `sudo apt -o Acquire::http::No-Cache=true update`
   The same option works with `install`.
3. Still the same? Use another server. Your files in `/etc/apt/` name it, for example
   `http://de.archive.ubuntu.com/ubuntu`. Without the `de.`, you get the main server.

Don't turn the check off. It protects you from broken and changed packages.
