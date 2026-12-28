entry=python/variable-before-assignment

cause() {
  write app.py <<'E'
  count = 0

  def add_one():
      count += 1

  add_one()
  print(count)
E
}

try() {
  "$PYTHON" app.py
}

fix() {
  write app.py <<'E'
  def add_one(count):
      return count + 1

  count = add_one(0)
  print(count)
E
}
