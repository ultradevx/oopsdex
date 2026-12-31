entry=python/string-to-float

cause() {
  write app.py <<'E'
  price = "12,5"
  print("The price is", float(price))
E
}

try() {
  "$PYTHON" app.py
}

works() {
  "$PYTHON" app.py | shows 'The price is 12.5'
}

fix_1() {
  sed -i 's/float(price)/float(price.replace(",", "."))/' app.py
}
