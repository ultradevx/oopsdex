---
title: Another transaction holds the row too long (MySQL 1205)
match: 'Lock wait timeout exceeded; try restarting transaction'
example:
  - 'ERROR 1205 (HY000) at line 1: Lock wait timeout exceeded; try restarting transaction'
  - 'SQLSTATE[HY000]: General error: 1205 Lock wait timeout exceeded; try restarting transaction'
links: https://dev.mysql.com/doc/refman/8.4/en/innodb-error-handling.html
---

## Cause
Another connection changed the same row and has not finished its transaction, so yours
gave up waiting.

## Fix
1. Run `SHOW PROCESSLIST;` to see who is connected. A long `Sleep` can be a forgotten
   transaction.
2. Finish transactions quickly with `COMMIT` or `ROLLBACK`
3. If nobody can finish the forgotten transaction, close its connection. MySQL then takes
   its changes back. Use the `Id` from the list: `KILL <id>;`
4. Do not wait for another server or a person inside a transaction.
5. Then run your statement again.
