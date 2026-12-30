---
title: apt doesn't have the key of this repository
match:
  - 'signatures couldn.t be verified because the public key is not available: NO_PUBKEY'
  - 'Missing key [0-9A-F]{16,}, which is needed to verify signature'
example:
  - 'W: GPG error: http://packages.example.com stable InRelease: The following signatures couldn''t be verified because the public key is not available: NO_PUBKEY A26D7D8CFB30046F'
  - 'Missing key CF310EEA75582FF75DBCF699A26D7D8CFB30046F, which is needed to verify signature.'
links:
  - https://manpages.ubuntu.com/manpages/noble/man5/sources.list.5.html
  - https://manpages.ubuntu.com/manpages/noble/man8/apt-secure.8.html
---

## Cause
A repository is signed. `apt` checks this with a key that you must install once. The
key is missing, it is in a file where `apt` doesn't look, or the owner has a new one.

## Fix
1. Find the address of the key on the official page of the repository, and save it:
   ```sh
   sudo install -d -m 0755 /etc/apt/keyrings
   curl -fsSL https://apt.example.com/key.asc |
     sudo tee /etc/apt/keyrings/example.asc > /dev/null
   sudo chmod a+r /etc/apt/keyrings/example.asc
   ```
   A text key, with `BEGIN PGP PUBLIC KEY` in its first line, needs the ending `.asc`. A
   binary key needs `.gpg`. With the wrong ending, `apt` ignores the key.
2. Name this file in the line of the repository, in `/etc/apt/sources.list.d/`:
   `deb [signed-by=/etc/apt/keyrings/example.asc] https://apt.example.com stable main`
   In a file that ends with `.sources`, it is a line of its own:
   `Signed-By: /etc/apt/keyrings/example.asc`
3. Run `sudo apt update`. Is the error still there? Then see which keys are in the file:
   `gpg --show-keys --with-subkey-fingerprint /etc/apt/keyrings/example.asc`
   One of the long numbers must end like the one in the message.

`apt-key` is old, and new versions don't have it. Don't write `[trusted=yes]`: `apt` then
installs everything from there without a check, also from an attacker.
