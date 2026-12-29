# A Java variable is put into a system command

Tested on 2026-12-29 with Java 25.0.5.1, Spring Boot 4.2.1.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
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
````

## 2. Attack it
````sh
start_shop
# Look up: localhost; echo hacked-$((40+2))
page '/lookup?host=localhost;echo+hacked-$((40%2B2))' -g | shows hacked-42
````

The attack works:
````text
::1             localhost ip6-localhost ip6-loopback
hacked-42
````

## 3. What Oopsdex finds
````text
src/main/java/shop/Lookup.java:10
  var process = new ProcessBuilder("sh", "-c", "getent hosts " + host).start();
````

## 4. The safe code
````sh
sed -i 's/new ProcessBuilder(.*/new ProcessBuilder("getent", "hosts", host).start();/' src/main/java/shop/Lookup.java
````

## 5. Attack it again
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
````
