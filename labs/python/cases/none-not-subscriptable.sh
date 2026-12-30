entry=python/none-not-subscriptable

cause() {
  write app.py <<'E'
  items = [3, 1, 2]
  items = items.sort()
  print(items[0])
E
}

try() {
  "$PYTHON" app.py
}

fix_3() {
  # sort() gives back None. sorted() gives back the new list.
  sed -i 's/items\.sort()/sorted(items)/' app.py
}
