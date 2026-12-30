entry=python/file-not-found

cause() {
  write shop/app.py <<'E'
  print(open("data.csv", encoding="utf-8").read())
E
  write shop/data.csv <<'E'
  name,price
E
  # The script is run from the folder above its own.
  echo 'import runpy; runpy.run_path("shop/app.py", run_name="__main__")' > app.py
}

try() {
  "$PYTHON" app.py
}

fix_2() {
  write shop/app.py <<'E'
  from pathlib import Path

  file = Path(__file__).parent / "data.csv"
  print(file.read_text(encoding="utf-8"))
E
}
