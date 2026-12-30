entry=sqlite/database-is-locked

cause() {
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
}

try() {
  rm -f importing
  python3 shop/import.py & # another program, at the same time
  until [ -f importing ]; do sleep 0.1; done
  python3 shop/order.py || { wait; return 1; }
  wait
}

works() {
  # Both programs must have saved their order.
  python3 -c 'import sqlite3; print(sqlite3.connect("shop/shop.db").execute("SELECT product FROM orders").fetchall())' |
    grep Shirt | grep Hat
}

fix_1() {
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
}

fix_3() {
  sed -i 's/timeout=1)/timeout=20)/' shop/order.py
}
