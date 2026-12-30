---
title: Elixir waited too long for a database connection
match: 'connection not available and request was dropped from queue'
example: '** (DBConnection.ConnectionError) [Elixir.Shop.Repo] connection not available and request was dropped from queue after 5788ms.'
links:
  - https://hexdocs.pm/db_connection/DBConnection.html
  - https://hexdocs.pm/ecto_sql/Ecto.Adapters.Postgres.html
---

## Cause
Every query borrows a connection from the pool. All of them were busy for too long, or
the app has no connection at all because it can't reach the database.

## Fix
1. Look for "failed to connect" above this error. Then the pool isn't the problem: start
   the database, and check the host, port and password in `config/`.
2. Look for slow queries. In the log, `db=1004.2ms` is the time of the query and `queue=`
   the time it waited for a connection. A slow query often needs an index.
3. Don't do slow things inside `Repo.transaction`, like a request to another service.
   The transaction keeps its connection until it ends.
4. If all queries are fast and there are just many of them, use a bigger pool:
   ```elixir
   config :shop, Shop.Repo, pool_size: 20
   ```
   In production, a new Phoenix project takes the size from the variable `POOL_SIZE`.

Every running copy of your app has its own pool. All pools together must stay below the
limit of the database, which is `max_connections` in PostgreSQL.

A higher `:queue_target` only makes requests wait longer. It doesn't make them faster.
