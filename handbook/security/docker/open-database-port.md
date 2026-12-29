---
title: Everybody in the network can reach the database in Docker
files:
  - '*compose*.yml'
  - '*compose*.yaml'
yaml: 'services.*.ports[]: ^(0\.0\.0\.0:|\[::\]:)?(\d+|\$\{\w+:?-\d+\}):(3306|5432|6379|27017|9200|11211)(/tcp)?$'
unsafe:
  - |
    services:
      db:
        image: postgres:18
        ports:
          - "5432:5432"
  - |
    services:
      cache:
        ports: ["0.0.0.0:6380:6379"]
  - |
    services:
      mysql:
        ports:
          - "${FORWARD_DB_PORT:-3306}:3306"
safe:
  - |
    services:
      db:
        image: postgres:18
        ports:
          - "127.0.0.1:5432:5432"
  - |
    services:
      db:
        image: postgres:18
        expose:
          - "5432"
  - |
    services:
      app:
        ports:
          - "8080:80"
links: https://docs.docker.com/engine/network/port-publishing/
---

## Risk
`5432:5432` opens the port on every network of the computer, and Docker goes around the
firewall `ufw`. On a server, the whole internet can then try passwords, and a database
without a password, like Redis at first, is open to everybody.

## Fix
1. Only your own computer needs it, for example to look into the database? Write its
   address in front:
   ```yaml
   ports:
     - "127.0.0.1:5432:5432"
   ```
2. Only other containers need it? Remove `ports`. In the same Compose file, they reach
   it with the name of the service, like `db:5432`.
3. Start it again with `docker compose up -d`, and look at the result with
   `docker compose ps`. It must say `127.0.0.1:5432->5432/tcp`, and not `0.0.0.0`.
