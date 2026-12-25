---
title: An earlier command in this PostgreSQL transaction failed
match: 'current transaction is aborted, commands ignored until end of transaction block'
example: 'ERROR:  current transaction is aborted, commands ignored until end of transaction block'
links:
  - https://www.postgresql.org/docs/current/tutorial-transactions.html
  - https://www.postgresql.org/docs/current/sql-rollback-to.html
---

## Cause
This is never the real problem. An earlier command in the same transaction failed, and
PostgreSQL now ignores everything until the transaction ends.

## Fix
1. Look further up in the log for the **first** error, and fix that one.
2. End the broken transaction: `ROLLBACK;`
   In code, do it when an error is caught, like `conn.rollback()` in Python. Otherwise the
   next query on this connection fails too.
3. If one command may fail and the rest should go on, set a point to go back to:
   ```sql
   SAVEPOINT before_insert;
   -- the command that may fail
   ROLLBACK TO before_insert; -- only if it failed
   ```
   In Django, `with transaction.atomic():` around that command does the same.
