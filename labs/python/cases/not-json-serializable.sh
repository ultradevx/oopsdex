entry=python/not-json-serializable

cause() {
  write app.py <<'E'
  import json
  from datetime import datetime

  order = {"created": datetime(2025, 1, 31)}
  print(json.dumps(order))
E
}

try() {
  "$PYTHON" app.py
}

fix() {
  sed -i 's/datetime(2025, 1, 31)}/datetime(2025, 1, 31).isoformat()}/' app.py
}
