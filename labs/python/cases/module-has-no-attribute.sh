entry=python/module-has-no-attribute

cause() {
  write app.py <<'E'
  import time

  start = time.clock()
  print(start)
E
}

try() {
  "$PYTHON" app.py
}

fix_3() {
  # Python 3.8 removed time.clock().
  sed -i 's/time\.clock()/time.perf_counter()/' app.py
}
