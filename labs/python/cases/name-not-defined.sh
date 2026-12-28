entry=python/name-not-defined

cause() {
  write app.py <<'E'
  def add(prices):
      total = sum(prices)

  add([5, 7])
  print(total)
E
}

try() {
  "$PYTHON" app.py
}

fix() {
  # Give the value back with "return", and keep it.
  sed -i 's/^    total = sum(prices)$/    return sum(prices)/; s/^add(\[5, 7\])$/total = add([5, 7])/' app.py
}
