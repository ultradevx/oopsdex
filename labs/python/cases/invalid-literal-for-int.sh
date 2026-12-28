entry=python/invalid-literal-for-int

cause() {
  write app.py <<'E'
  text = "12,50"
  print(int(text))
E
}

try() {
  "$PYTHON" app.py
}

fix() {
  write app.py <<'E'
  from decimal import Decimal

  text = "12,50"
  print(Decimal(text.replace(",", ".")))
E
}
