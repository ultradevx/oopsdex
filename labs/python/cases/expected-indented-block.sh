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

fix_1() {
  # Four spaces before the line that belongs to the "if".
  sed -i 's/^print/    print/' app.py
}

fix_2() {
  # What belongs to the "if" comes later.
  sed -i 's/^if user:$/&\n    pass  # comes later/' app.py
}
