entry=java/cannot-find-symbol

cause() {
  write src/main/java/shop/Cart.java <<'E'
  package shop;

  class Cart {
      List<String> products = List.of("Tea", "Cup");
  }
E
}

try() {
  build_shop
}

fix_2() {
  sed -i 's/^package shop;/package shop;\n\nimport java.util.List;/' src/main/java/shop/Cart.java
}
