entry=python/argument-missing

cause() {
  write app.py <<'E'
  class Cart:
      def add(self, item):
          if item is not None:
              print(item)

  cart = Cart()
  cart.add()
E
}

try() {
  "$PYTHON" app.py
}

fix_1() {
  sed -i 's/cart.add()/cart.add("apple")/' app.py
}

fix_3() {
  sed -i 's/def add(self, item):/def add(self, item=None):/' app.py
}
