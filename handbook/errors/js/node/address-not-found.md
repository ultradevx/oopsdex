---
title: Node.js can't find the address of a server
match: 'getaddrinfo (ENOTFOUND|EAI_AGAIN)'
example:
  - 'Error: getaddrinfo ENOTFOUND api.example.com'
  - 'Error: getaddrinfo EAI_AGAIN db'
links:
  - https://nodejs.org/api/errors.html#common-system-errors
  - https://docs.docker.com/compose/how-tos/networking/
---

## Cause
Every name of a server belongs to an address with numbers, and your computer didn't find
the one for this name. The name is after `ENOTFOUND`. With `EAI_AGAIN`, there was no
answer to the question at all, often because there is no internet.

## Fix
1. Read the name in the message letter by letter. Is it `undefined`? Then a setting is
   missing, often in `.env`.
2. `host` is only the name, without `https://` and without a path:
   ```js
   http.get({ host: "example.com", path: "/api" });   // right
   http.get({ host: "https://example.com/api" });     // wrong
   ```
3. If the name is a service from your compose file, like `db`, only containers know it.
   For a program outside of Docker, publish the port and use `localhost`.
4. If your program runs in Docker too, both containers must run, and must be in the same
   network. Check it with `docker compose ps -a`.
5. Try the name without your program: `nslookup api.example.com`
   If that fails too, check your internet, your VPN and your DNS settings.
