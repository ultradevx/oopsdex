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

fix_1() {
  sed -i 's/datetime(2025, 1, 31)}/datetime(2025, 1, 31).isoformat()}/' app.py
}

fix_2() {
  write app.py <<'E'
  import json
  from datetime import date, datetime

  def to_json(value):
      if isinstance(value, (date, datetime)):
          return value.isoformat()
      raise TypeError(f"{type(value).__name__} is not JSON serializable")

  order = {"created": datetime(2025, 1, 31)}
  print(json.dumps(order, default=to_json))
E
}
