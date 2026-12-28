entry=python/cannot-import-name

cause() {
  write app.py <<'E'
  from collections import Mapping

  print(isinstance({}, Mapping))
E
}

try() {
  "$PYTHON" app.py
}

fix() {
  # Since Python 3.10, Mapping is only in collections.abc.
  sed -i 's/^from collections import/from collections.abc import/' app.py
}
