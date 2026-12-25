---
title: This value is already in the PostgreSQL table
match: 'duplicate key value violates unique constraint'
example:
  - 'ERROR:  duplicate key value violates unique constraint "users_email_key"'
  - 'ERROR:  duplicate key value violates unique constraint "orders_pkey"'
links:
  - https://www.postgresql.org/docs/current/sql-insert.html#SQL-ON-CONFLICT
  - https://www.postgresql.org/docs/current/functions-sequence.html
---

## Cause
The column allows each value only once, and another row already has it. The next line
says which one: `Key (email)=(ana@example.com) already exists.`

## Fix
1. If a person typed the value, like an email address, show them a clear message. Two
   requests can come at the same time, so handle this error even if you check first.
2. If the row may already exist, tell PostgreSQL what to do then:
   - Keep the old row: `INSERT ... ON CONFLICT (email) DO NOTHING`
   - Change it: `INSERT ... ON CONFLICT (email) DO UPDATE SET name = EXCLUDED.name`
3. If the name ends with `_pkey` after an import, the counter for new IDs is behind.
   Set it to the highest ID (here for the table `orders`):
   ```sql
   SELECT setval(pg_get_serial_sequence('orders', 'id'), (SELECT max(id) FROM orders));
   ```

Don't remove the constraint. It protects your data from double entries.
