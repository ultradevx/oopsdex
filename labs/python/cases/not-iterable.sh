entry=python/not-iterable

cause() {
  write app.py <<'E'
  names = ["Bo", "Ana"]
  for name in names.sort():
      print(name)
E
}

try() {
  "$PYTHON" app.py
}

fix_2() {
  sed -i 's/names\.sort()/sorted(names)/' app.py
}
