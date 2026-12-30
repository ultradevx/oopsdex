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

fix_1() {
  write app.py <<'E'
  count = 0

  def add_one(count):
      return count + 1

  count = add_one(count)
  print(count)
E
}

fix_3() {
  sed -i 's/^def add_one():$/&\n    global count/' app.py
}
