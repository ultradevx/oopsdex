---
title: SQLite can't find the table
match: 'sqlite3\.OperationalError: no such table'
example: 'sqlite3.OperationalError: no such table: users'
links: https://docs.python.org/3/library/sqlite3.html#sqlite3.connect
---

## Cause
The table isn't in the file that was opened. The tables were never created, or a relative
path opened a different, empty database from another folder.

## Fix
1. Create the tables first: run your migrations or your `CREATE TABLE` script.
2. Print the full path of the file you open: `print(os.path.abspath("app.db"))`
3. Build the path from your script's folder:
   `sqlite3.connect(Path(__file__).parent / "app.db")`
4. See the tables in a file: `sqlite3 app.db ".tables"`
