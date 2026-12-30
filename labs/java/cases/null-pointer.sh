entry=java/null-pointer

cause() {
  write src/main/java/shop/Prices.java <<'E'
  package shop;

  import java.util.Map;
  import org.springframework.web.bind.annotation.GetMapping;
  import org.springframework.web.bind.annotation.RestController;

  @RestController
  class Prices {
      private final Map<String, String> prices = Map.of("tea", "2 euros");

      @GetMapping("/price")
      String price(String of) {
          String price = prices.get(of);
          return price.toUpperCase();
      }
  }
E
}

try() {
  visit '/price?of=coffee'
}

fix_2() {
  # Somebody forgot this product.
  sed -i 's/Map.of("tea", "2 euros")/Map.of("tea", "2 euros", "coffee", "3 euros")/' src/main/java/shop/Prices.java
}

fix_3() {
  sed -i 's/return price.toUpperCase();/if (price != null) {\n            return price.toUpperCase();\n        }\n        return "We have no " + of;/' src/main/java/shop/Prices.java
}
