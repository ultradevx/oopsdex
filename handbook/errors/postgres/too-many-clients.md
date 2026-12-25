---
title: PostgreSQL has no free connection left
match:
  - 'sorry, too many clients already'
  - 'remaining connection slots are reserved for'
example:
  - 'FATAL:  sorry, too many clients already'
  - 'FATAL:  remaining connection slots are reserved for roles with the SUPERUSER attribute'
links:
  - https://www.postgresql.org/docs/current/runtime-config-connection.html
  - https://www.pgbouncer.org/
---

## Cause
PostgreSQL normally allows 100 connections at the same time, and all are in use. Often the
app opens a new one for each request, or doesn't close them.

## Fix
1. See who has them. If you can't connect, stop your app first:
   ```sql
   SELECT application_name, state, count(*) FROM pg_stat_activity GROUP BY 1, 2;
   ```
   Many with `idle` means that they are open, but nobody uses them.
2. In development, restart the app. Tools that reload your code, like `next dev`, often
   leave old connections open. Keep the client in `globalThis`, so it's created only once.
3. Create one pool when the app starts, and use it everywhere. Don't create it inside a
   request: `const pool = new Pool({ max: 10 });`
   Count all copies of the app: 10 copies with 10 connections are already 100.
4. For serverless functions, put a pool like PgBouncer in front of the database. Many
   hosts have one ready, with its own address.

A higher `max_connections` needs more memory and a restart, and often only hides the
problem.
