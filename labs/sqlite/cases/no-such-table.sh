entry=sqlite/no-such-table

cause() {
  write shop/app.py <<'E'
  import sqlite3

  db = sqlite3.connect("shop.db")
  print(db.execute("SELECT * FROM orders").fetchall())
E
}

try() {
  # From another folder. SQLite makes a new and empty shop.db here, instead of an error.
  python3 shop/app.py
}

fix_3() {
  write shop/app.py <<'E'
  import sqlite3
  from pathlib import Path

  db = sqlite3.connect(Path(__file__).parent / "shop.db")
  print(db.execute("SELECT * FROM orders").fetchall())
E
}
