entry=python/expected-indented-block

cause() {
  write app.py <<'E'
  user = "Ana"
  if user:
  print("Hello", user)
E
}

try() {
  "$PYTHON" app.py
}

fix() {
  # Four spaces before the line that belongs to the "if".
  sed -i 's/^print/    print/' app.py
}
