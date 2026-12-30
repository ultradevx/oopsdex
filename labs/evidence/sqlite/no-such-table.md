# SQLite can't find the table

Tested on 2026-12-30 with Python 3.15.3, SQLite 3.46.1.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write shop/app.py <<'E'
import sqlite3

db = sqlite3.connect("shop.db")
print(db.execute("SELECT * FROM orders").fetchall())
E
````

## 2. Run the app
````sh
# From another folder. SQLite makes a new and empty shop.db here, instead of an error.
python3 shop/app.py
````

It fails with the real error:
````text
Traceback (most recent call last):
  File "/app/shop/app.py", line 4, in <module>
    print(db.execute("SELECT * FROM orders").fetchall())
          ~~~~~~~~~~^^^^^^^^^^^^^^^^^^^^^^^^
sqlite3.OperationalError: no such table: orders
````

## 3. What Oopsdex says
````text
❌ SQLite can't find the table
   sqlite3.OperationalError: no such table: orders
````

## 4. Step 3 of the fix

> 3. Build the path from your script's folder:
>    `sqlite3.connect(Path(__file__).parent / "app.db")`

````sh
write shop/app.py <<'E'
import sqlite3
from pathlib import Path

db = sqlite3.connect(Path(__file__).parent / "shop.db")
print(db.execute("SELECT * FROM orders").fetchall())
E
````

Ran with Python 3.15.3, SQLite 3.46.1.
The error is gone:
````text
[(1, 'Shoes')]
````
