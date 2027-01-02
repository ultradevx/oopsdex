entry=python/list-index

cause() {
  write app.py <<'E'
  items = ["apple", "mango"]
  print(items[len(items)])
E
}

try() {
  "$PYTHON" app.py
}

fix_2() {
  sed -i 's/items\[len(items)\]/items[-1]/' app.py
}
