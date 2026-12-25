---
title: Another connection is writing to the SQLite database
match: 'database is locked'
example:
  - 'sqlite3.OperationalError: database is locked'
  - 'SQLSTATE[HY000]: General error: 5 database is locked'
  - 'SqliteError: database is locked'
links:
  - https://docs.python.org/3/library/sqlite3.html
  - https://sqlite.org/lockingv3.html
---

## Cause
SQLite lets only one connection write at a time. Another one has not finished, and your
program gave up waiting.

## Fix
1. End every write quickly. In Python, call `commit()` or use `with connection:` around
   it. In Laravel, keep slow work like requests out of `DB::transaction`.
2. Close programs that hold the file open for writing, like a database viewer.
3. Wait longer before giving up:
   - Python: `sqlite3.connect("app.db", timeout=20)`
   - Laravel, for `sqlite` in `config/database.php`: `'busy_timeout' => 5000,`
4. If many users write at the same time, use a server database such as PostgreSQL.
