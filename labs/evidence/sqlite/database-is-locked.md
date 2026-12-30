# Another connection is writing to the SQLite database

Tested on 2026-12-30 with Python 3.15.3, SQLite 3.46.1.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write shop/import.py <<'E'
import sqlite3
import time
from pathlib import Path

db = sqlite3.connect("shop/shop.db")
db.execute("INSERT INTO orders (product) VALUES ('Shirt')")
Path("importing").touch()
time.sleep(4)  # it asks a slow website for the price
db.commit()
E
write shop/order.py <<'E'
import sqlite3

with sqlite3.connect("shop/shop.db", timeout=1) as db:
    db.execute("INSERT INTO orders (product) VALUES ('Hat')")
    print(db.execute("SELECT product FROM orders").fetchall())
E
````

## 2. Run the app
````sh
rm -f importing
python3 shop/import.py & # another program, at the same time
until [ -f importing ]; do sleep 0.1; done
python3 shop/order.py || { wait; return 1; }
wait
````

It fails with the real error:
````text
Traceback (most recent call last):
  File "/app/shop/order.py", line 4, in <module>
    db.execute("INSERT INTO orders (product) VALUES ('Hat')")
    ~~~~~~~~~~^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
sqlite3.OperationalError: database is locked
````

## 3. What Oopsdex says
````text
❌ Another connection is writing to the SQLite database
   database is locked
````

## 4. Step 1 of the fix

> 1. End every write quickly. In Python, call `commit()` or use `with connection:` around
>    it. In Laravel, keep slow work like requests out of `DB::transaction`.

````sh
# The slow work comes first, and the write ends at once.
write shop/import.py <<'E'
import sqlite3
import time
from pathlib import Path

Path("importing").touch()
time.sleep(4)  # it asks a slow website for the price
with sqlite3.connect("shop/shop.db") as db:
    db.execute("INSERT INTO orders (product) VALUES ('Shirt')")
E
````

Ran with Python 3.15.3, SQLite 3.46.1.
The error is gone:
````text
[('Shoes',), ('Shirt',), ('Hat',)]
````

## 5. Step 3 of the fix

> 3. Wait longer before giving up:
>    - Python: `sqlite3.connect("app.db", timeout=20)`
>    - Laravel, for `sqlite` in `config/database.php`: `'busy_timeout' => 5000,`

````sh
sed -i 's/timeout=1)/timeout=20)/' shop/order.py
````

Ran with Python 3.15.3, SQLite 3.46.1.
The error is gone:
````text
[('Shoes',), ('Shirt',), ('Shirt',), ('Hat',)]
````
