# A Java variable is put into a system command

Tested on 2026-12-30 with Java 25.0.5.1.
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
# Or look up: --version
# The second one needs no shell. It gives the command an option.
page '/lookup?host=localhost;echo+hacked-$((40%2B2))' -g | shows hacked-42 ||
  page '/lookup?host=--version' | shows 'Free Software'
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

## 4. Steps 1 and 2 of the fix

> 1. Pass each part on its own, without `sh -c`. Then the variable is always one value:
>    `new ProcessBuilder("ping", "-c", "1", host).start();`

> 2. A value that starts with `-` can still be read as an option. So check it first, for
>    example that a host has only letters, numbers, dots and dashes, and no dash at the
>    start.

````sh
sed -i 's/new ProcessBuilder(.*/new ProcessBuilder("getent", "hosts", host).start();/' src/main/java/shop/Lookup.java
sed -i 's/^ *var process/        if (!host.matches("[A-Za-z0-9.][A-Za-z0-9.-]*")) {\n            return "This is not a host";\n        }\n&/' src/main/java/shop/Lookup.java
````

Ran with Java 25.0.5.1.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
This is not a host
This is not a host
````
