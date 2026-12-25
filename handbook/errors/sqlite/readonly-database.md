---
title: SQLite may not write to the database file
match: 'attempt to write a readonly database'
example:
  - 'sqlite3.OperationalError: attempt to write a readonly database'
  - 'SQLSTATE[HY000]: General error: 8 attempt to write a readonly database'
  - 'SqliteError: attempt to write a readonly database'
links:
  - https://docs.python.org/3/library/sqlite3.html
  - https://sqlite.org/rescode.html
---

## Cause
The database can be read but not written. The file or its folder is write protected,
or it was opened as read only.

## Fix
1. Check that the file is not read only, and that your program's user may write to it.
2. The folder must be writable too, because SQLite creates a second file there.
   In Laravel, that is normally the folder `database`.
3. If you connect with `mode=ro` in the address, remove it to be able to write.
4. In a container or on a host, keep the database in a folder that can be written.
