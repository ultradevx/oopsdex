entry=python/recursion-depth

cause() {
  write app.py <<'E'
  def total(n):
      if n == 0:
          return 0
      return n + total(n - 1)

  print(total(-1))
E
}

try() {
  "$PYTHON" app.py
}

fix_2() {
  # A negative number never gets to 0, so also stop below it.
  sed -i 's/if n == 0:/if n <= 0:/' app.py
}
