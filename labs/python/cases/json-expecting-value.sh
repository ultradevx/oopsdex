entry=python/json-expecting-value

cause() {
  write app.py <<'E'
  import json

  with open("user.json", encoding="utf-8") as file:
      file.read()
      print(json.load(file))
E
  echo '{"name": "Ana"}' > user.json
}

try() {
  "$PYTHON" app.py
}

fix_4() {
  # A file can be read only once, so use the text that was already read.
  sed -i 's/^    file.read()$/    text = file.read()/; s/json.load(file)/json.loads(text)/' app.py
}
