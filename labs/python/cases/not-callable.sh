entry=python/not-callable

cause() {
  write app.py <<'E'
  str = "hello"
  print(str(5))
E
}

try() {
  "$PYTHON" app.py
}

fix() {
  # The variable replaced the function str, so rename it.
  sed -i 's/^str = /text = /' app.py
}
