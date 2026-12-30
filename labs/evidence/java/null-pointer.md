# Java code uses an object that is null

Tested on 2026-12-30 with Java 25.0.5.1.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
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
````

## 2. Run the app
````sh
visit '/price?of=coffee'
````

It fails with the real error:
````text
GET /price?of=coffee: HTTP 500
2026-12-30T22:22:29.513Z ERROR 4886 --- [shop] [io-20608-exec-2] o.a.c.c.C.[.[.[/].[dispatcherServlet]    : Servlet.service() for servlet [dispatcherServlet] in context with path [] threw exception [Request processing fa
java.lang.NullPointerException: Cannot invoke "String.toUpperCase()" because "price" is null
	at shop.Prices.price(Prices.java:14) ~[!/:0.0.1-SNAPSHOT]
	at java.base/jdk.internal.reflect.DirectMethodHandleAccessor.invoke(DirectMethodHandleAccessor.java:104) ~[na:na]
	at java.base/java.lang.reflect.Method.invoke(Method.java:565) ~[na:na]
	at org.springframework.web.method.support.InvocableHandlerMethod.doInvoke(InvocableHandlerMethod.java:241) ~[spring-web-7.1.1.jar!/:7.1.1]
````

## 3. What Oopsdex says
````text
❌ Java code uses an object that is null
   java.lang.NullPointerException: Cannot invoke "String.toUpperCase()" because "price" is null] with root cause
````

## 4. Step 2 of the fix

> 2. Find out why it is null, and give it a value there. This is the real fix.

````sh
# Somebody forgot this product.
sed -i 's/Map.of("tea", "2 euros")/Map.of("tea", "2 euros", "coffee", "3 euros")/' src/main/java/shop/Prices.java
````

Ran with Java 25.0.5.1.
The error is gone:
````text
GET /price?of=coffee: HTTP 200
3 EUROS
````

## 5. Step 3 of the fix

> 3. If null is normal here, check it first:
>    ```java
>    if (name != null) {
>        System.out.println(name.length());
>    }
>    ```

````sh
sed -i 's/return price.toUpperCase();/if (price != null) {\n            return price.toUpperCase();\n        }\n        return "We have no " + of;/' src/main/java/shop/Prices.java
````

Ran with Java 25.0.5.1.
The error is gone:
````text
GET /price?of=coffee: HTTP 200
We have no coffee
````
