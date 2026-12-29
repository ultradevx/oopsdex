entry=security/java/shell-command

unsafe() {
  write src/main/java/shop/Lookup.java <<'E'
  package shop;

  import org.springframework.web.bind.annotation.GetMapping;
  import org.springframework.web.bind.annotation.RestController;

  @RestController
  class Lookup {
      @GetMapping("/lookup")
      String lookup(String host) throws Exception {
          var process = new ProcessBuilder("sh", "-c", "getent hosts " + host).start();
          return new String(process.getInputStream().readAllBytes());
      }
  }
E
}

works() {
  start_shop
  page '/lookup?host=localhost' | shows localhost
}

attack() {
  start_shop
  # Look up: localhost; echo hacked-$((40+2))
  page '/lookup?host=localhost;echo+hacked-$((40%2B2))' -g | shows hacked-42
}

safe() {
  sed -i 's/new ProcessBuilder(.*/new ProcessBuilder("getent", "hosts", host).start();/' src/main/java/shop/Lookup.java
}
