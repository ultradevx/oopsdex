# Java turns data from a visitor into objects

Tested on 2026-12-30 with Java 25.0.5.1.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
write src/main/java/shop/Order.java <<'E'
package shop;

import java.io.Serializable;

public class Order implements Serializable {
    public String product;
}
E
# Many libraries have a class like this one, which does something while Java builds it.
write src/main/java/shop/TemporaryFile.java <<'E'
package shop;

import java.io.IOException;
import java.io.ObjectInputStream;
import java.io.Serializable;
import java.nio.file.Files;
import java.nio.file.Path;

public class TemporaryFile implements Serializable {
    public String name;

    private void readObject(ObjectInputStream in) throws IOException, ClassNotFoundException {
        in.defaultReadObject();
        Files.deleteIfExists(Path.of(name)); // left over from the last time
    }
}
E
write src/main/java/shop/Orders.java <<'E'
package shop;

import jakarta.servlet.http.HttpServletRequest;
import java.io.ObjectInputStream;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RestController;

@RestController
class Orders {
    @PostMapping("/orders")
    String order(HttpServletRequest request) throws Exception {
        var order = (Order) new ObjectInputStream(request.getInputStream()).readObject();
        return "Ordered: " + order.product;
    }
}
E
# The program of a customer, and the one of an attacker, who only knows the names of the classes.
write clients/Customer.java <<'E'
import java.io.ObjectOutputStream;

public class Customer {
    public static void main(String[] args) throws Exception {
        var order = new shop.Order();
        order.product = "Tea";
        new ObjectOutputStream(System.out).writeObject(order);
    }
}
E
write clients/Attacker.java <<'E'
import java.io.ObjectOutputStream;

public class Attacker {
    public static void main(String[] args) throws Exception {
        var file = new shop.TemporaryFile();
        file.name = "customers.txt";
        new ObjectOutputStream(System.out).writeObject(file);
    }
}
E
````

## 2. Attack it
````sh
echo "All our customers" > customers.txt
start_shop
java -cp target/classes clients/Attacker.java | page /orders --data-binary @- -H 'Content-Type: application/octet-stream'
echo
if [ -e customers.txt ]; then echo "customers.txt is still there"; return 1; fi
echo "customers.txt is gone"
````

The attack works:
````text
{"timestamp":"2026-12-30T22:24:10.502Z","status":500,"error":"Internal Server Error","path":"/orders"}
customers.txt is gone
````

## 3. What Oopsdex finds
````text
src/main/java/shop/Orders.java:12
  var order = (Order) new ObjectInputStream(request.getInputStream()).readObject();
````

## 4. Step 1 of the fix

> 1. Use a format that only contains data, like JSON:
>    `new ObjectMapper().readValue(request.getInputStream(), Order.class)`

````sh
# A format that only contains data, on both sides
sed -i 's/(Order) new ObjectInputStream(request.getInputStream()).readObject()/new ObjectMapper().readValue(request.getInputStream(), Order.class)/
  s/import java.io.ObjectInputStream;/import tools.jackson.databind.ObjectMapper;/' src/main/java/shop/Orders.java
sed -i "s/new ObjectOutputStream(System.out).writeObject(order);/System.out.print(\"{\\\\\"product\\\\\": \\\\\"\" + order.product + \"\\\\\"}\");/" clients/Customer.java
````

Ran with Java 25.0.5.1.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
{"timestamp":"2026-12-30T22:24:24.586Z","status":500,"error":"Internal Server Error","path":"/orders"}
customers.txt is still there
````
