# A small shop in Python with its SQLite database. Python and Node.js bring SQLite with them,
# so nothing has to be installed.

setup() {
  write shop/create.sql <<'E'
  CREATE TABLE orders (id INTEGER PRIMARY KEY, product TEXT);
  INSERT INTO orders (product) VALUES ('Shoes');
E
  # The folder comes from the script, so this works from everywhere.
  write shop/migrate.py <<'E'
  import sqlite3
  from pathlib import Path

  here = Path(__file__).parent
  with sqlite3.connect(here / "shop.db") as db:
      db.executescript((here / "create.sql").read_text())
E
  python3 shop/migrate.py
}

versions() {
  python3 -c 'import platform, sqlite3; print("Python", platform.python_version(), "with SQLite", sqlite3.sqlite_version)'
  node -p '`Node.js ${process.versions.node} with SQLite ${process.versions.sqlite}`'
}
