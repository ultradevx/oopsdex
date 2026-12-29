# SQLite can't find the table

Tested on 2026-12-29 with Python 3.15.3 with SQLite 3.46.1, Node.js 26.15.0 with SQLite 3.54.1.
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

## 4. Apply the fix
````sh
write shop/app.py <<'E'
import sqlite3
from pathlib import Path

db = sqlite3.connect(Path(__file__).parent / "shop.db")
print(db.execute("SELECT * FROM orders").fetchall())
E
````

## 5. Run it again
The error is gone:
````text
[(1, 'Shoes')]
````
