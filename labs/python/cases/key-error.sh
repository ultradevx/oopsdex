entry=python/key-error

cause() {
  write app.py <<'E'
  user = {"id": 5}
  print("Hello", user["name"])
E
}

try() {
  "$PYTHON" app.py
}

fix_2() {
  sed -i 's/user\["name"\]/user.get("name", "Guest")/' app.py
}
