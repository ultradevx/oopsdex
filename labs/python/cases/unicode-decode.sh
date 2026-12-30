entry=python/unicode-decode

cause() {
  write app.py <<'E'
  with open("data.csv", encoding="utf-8") as f:
      print(f.read())
E
  # "Café" saved as Windows-1252, like an old Excel file.
  printf 'Caf\351\n' > data.csv
}

try() {
  "$PYTHON" app.py
}

fix_1() {
  sed -i 's/encoding="utf-8"/encoding="cp1252"/' app.py
}

fix_3() {
  sed -i 's/encoding="utf-8"/&, errors="replace"/' app.py
}
