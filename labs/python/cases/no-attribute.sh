entry=python/no-attribute

cause() {
  write app.py <<'E'
  lines = ["red green"]
  print(lines.split())
E
}

try() {
  "$PYTHON" app.py
}

fix_4() {
  # One item of the list, not the whole list.
  sed -i 's/lines\.split()/lines[0].split()/' app.py
}
