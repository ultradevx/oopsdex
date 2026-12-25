---
title: Another connection is writing to the SQLite database
match: 'OperationalError: database is locked'
example: 'sqlite3.OperationalError: database is locked'
links:
  - https://docs.python.org/3/library/sqlite3.html
  - https://sqlite.org/lockingv3.html
---

## Cause
SQLite lets only one connection write at a time. Another one has not finished, and your
program gave up waiting.

## Fix
1. End every write quickly: call `commit()`, or use `with connection:` around it.
2. Close programs that hold the file open for writing, like a database viewer.
3. Wait longer before giving up: `sqlite3.connect("app.db", timeout=20)`
4. If many users write at the same time, use a server database such as PostgreSQL.
