# Spring beans depend on each other in a cycle

Tested on 2026-12-30 with Java 25.0.5.1, Spring Boot 4.2.1.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# Spring Boot can't create these two, because each one needs the other one first.
write src/main/java/shop/Orders.java <<'E'
package shop;

import org.springframework.stereotype.Service;

@Service
class Orders {
    private final Customers customers;

    Orders(Customers customers) {
        this.customers = customers;
    }

    String mailFor(String name) {
        return customers.emailOf(name);
    }
}
E
write src/main/java/shop/Customers.java <<'E'
package shop;

import org.springframework.stereotype.Service;

@Service
class Customers {
    private final Orders orders;

    Customers(Orders orders) {
        this.orders = orders;
    }

    String emailOf(String name) {
        return name + "@example.com";
    }

    String lastMail(String name) {
        return orders.mailFor(name);
    }
}
E
write src/main/java/shop/Mails.java <<'E'
package shop;

import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RestController;

@RestController
class Mails {
    private final Customers customers;

    Mails(Customers customers) {
        this.customers = customers;
    }

    @GetMapping("/mail")
    String mail(String name) {
        return customers.lastMail(name);
    }
}
E
````

## 2. Run the app
````sh
visit '/mail?name=ana' | shows ana@example.com
````

It fails with the real error:
````text
The web server didn't start:
2026-12-30T22:24:43.534Z  INFO 11071 --- [shop] [           main] shop.ShopApplication                     : Starting ShopApplication v0.0.1-SNAPSHOT using Java 25.0.5.1 with PID 11071 (/app/target/shop-0.0.1-SNAPSHOT.ja
2026-12-30T22:24:43.537Z  INFO 11071 --- [shop] [           main] shop.ShopApplication                     : No active profile set, falling back to 1 default profile: "default"
2026-12-30T22:24:44.703Z  INFO 11071 --- [shop] [           main] o.s.boot.tomcat.TomcatWebServer          : Tomcat initialized with port 20616 (http)
2026-12-30T22:24:44.720Z  INFO 11071 --- [shop] [           main] o.apache.catalina.core.StandardService   : Starting service [Tomcat]
2026-12-30T22:24:44.721Z  INFO 11071 --- [shop] [           main] o.apache.catalina.core.StandardEngine    : Starting Servlet engine: [Apache Tomcat/11.0.30]
2026-12-30T22:24:44.745Z  INFO 11071 --- [shop] [           main] b.w.c.s.WebApplicationContextInitializer : Root WebApplicationContext: initialization completed in 1136 ms
2026-12-30T22:24:44.813Z  WARN 11071 --- [shop] [           main] ConfigServletWebServerApplicationContext : Exception encountered during context initialization - cancelling refresh attempt: org.springframework.beans.fac
2026-12-30T22:24:44.815Z  INFO 11071 --- [shop] [           main] o.apache.catalina.core.StandardService   : Stopping service [Tomcat]
2026-12-30T22:24:44.829Z  INFO 11071 --- [shop] [           main] .s.b.a.l.ConditionEvaluationReportLogger : 
Error starting ApplicationContext. To display the condition evaluation report re-run your application with 'debug' enabled.
2026-12-30T22:24:44.843Z ERROR 11071 --- [shop] [           main] o.s.b.d.LoggingFailureAnalysisReporter   : 
***************************
APPLICATION FAILED TO START
***************************
Description:
The dependencies of some of the beans in the application context form a cycle:
┌─────┐
|  customers defined in URL [jar:nested:/app/target/shop-0.0.1-SNAPSHOT.jar/!BOOT-INF/classes/!/shop/Customers.class]
↑     ↓
|  orders defined in URL [jar:nested:/app/target/shop-0.0.1-SNAPSHOT.jar/!BOOT-INF/classes/!/shop/Orders.class]
└─────┘
Action:
Relying upon circular references is discouraged and they are prohibited by default. Update your application to remove the dependency cycle between beans. As a last resort, it may be possible to break the cycle automatica
````

## 3. What Oopsdex says
````text
❌ Spring beans depend on each other in a cycle
   The dependencies of some of the beans in the application context form a cycle:
````

## 4. Step 2 of the fix

> 2. Move the shared logic into a third bean that both services inject, breaking the
>    cycle.

````sh
# What both need goes into a third bean.
write src/main/java/shop/Emails.java <<'E'
package shop;

import org.springframework.stereotype.Service;

@Service
class Emails {
    String emailOf(String name) {
        return name + "@example.com";
    }
}
E
sed -i 's/Customers customers/Emails emails/; s/this.customers = customers/this.emails = emails/; s/customers.emailOf/emails.emailOf/' src/main/java/shop/Orders.java
````

Ran with Java 25.0.5.1, Spring Boot 4.2.1.
The error is gone:
````text
GET /mail?name=ana: HTTP 200
ana@example.com
````

## 5. Step 4 of the fix

> 4. As a temporary workaround, add `@Lazy` on one constructor parameter so Spring
>    injects a proxy first. Setting `spring.main.allow-circular-references=true` doesn't
>    help if the beans need each other in their constructors. Without constructors, it
>    only hides the design problem.

````sh
sed -i 's/Orders(Customers customers)/Orders(@Lazy Customers customers)/
  s/^import org.springframework.stereotype.Service;/import org.springframework.context.annotation.Lazy;\n&/' src/main/java/shop/Orders.java
````

Ran with Java 25.0.5.1, Spring Boot 4.2.1.
The error is gone:
````text
GET /mail?name=ana: HTTP 200
ana@example.com
````
