# Spring beans depend on each other in a cycle

Tested on 2026-12-29 with Java 25.0.5.1, Spring Boot 4.2.1.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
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
build_shop
````

## 2. Run the app
````sh
starts
````

It fails with the real error:
````text
2026-12-29T11:16:26.353Z  INFO 7777 --- [shop] [           main] shop.ShopApplication                     : Starting ShopApplication v0.0.1-SNAPSHOT using Java 25.0.5.1 with PID 7777 (/app/target/shop-0.0.1-SNAPSHOT.jar 
2026-12-29T11:16:26.355Z  INFO 7777 --- [shop] [           main] shop.ShopApplication                     : No active profile set, falling back to 1 default profile: "default"
2026-12-29T11:16:27.137Z  INFO 7777 --- [shop] [           main] o.s.boot.tomcat.TomcatWebServer          : Tomcat initialized with port 20616 (http)
2026-12-29T11:16:27.147Z  INFO 7777 --- [shop] [           main] o.apache.catalina.core.StandardService   : Starting service [Tomcat]
2026-12-29T11:16:27.148Z  INFO 7777 --- [shop] [           main] o.apache.catalina.core.StandardEngine    : Starting Servlet engine: [Apache Tomcat/11.0.30]
2026-12-29T11:16:27.164Z  INFO 7777 --- [shop] [           main] b.w.c.s.WebApplicationContextInitializer : Root WebApplicationContext: initialization completed in 769 ms
2026-12-29T11:16:27.204Z  WARN 7777 --- [shop] [           main] ConfigServletWebServerApplicationContext : Exception encountered during context initialization - cancelling refresh attempt: org.springframework.beans.fact
2026-12-29T11:16:27.205Z  INFO 7777 --- [shop] [           main] o.apache.catalina.core.StandardService   : Stopping service [Tomcat]
2026-12-29T11:16:27.214Z  INFO 7777 --- [shop] [           main] .s.b.a.l.ConditionEvaluationReportLogger : 
Error starting ApplicationContext. To display the condition evaluation report re-run your application with 'debug' enabled.
2026-12-29T11:16:27.222Z ERROR 7777 --- [shop] [           main] o.s.b.d.LoggingFailureAnalysisReporter   : 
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

## 4. Apply the fix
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
build_shop
````

## 5. Run it again
The error is gone:
````text
2026-12-29T11:16:30.716Z  INFO 8012 --- [shop] [           main] shop.ShopApplication                     : Starting ShopApplication v0.0.1-SNAPSHOT using Java 25.0.5.1 with PID 8012 (/app/target/shop-0.0.1-SNAPSHOT.jar 
2026-12-29T11:16:30.718Z  INFO 8012 --- [shop] [           main] shop.ShopApplication                     : No active profile set, falling back to 1 default profile: "default"
2026-12-29T11:16:31.526Z  INFO 8012 --- [shop] [           main] o.s.boot.tomcat.TomcatWebServer          : Tomcat initialized with port 20616 (http)
2026-12-29T11:16:31.539Z  INFO 8012 --- [shop] [           main] o.apache.catalina.core.StandardService   : Starting service [Tomcat]
2026-12-29T11:16:31.540Z  INFO 8012 --- [shop] [           main] o.apache.catalina.core.StandardEngine    : Starting Servlet engine: [Apache Tomcat/11.0.30]
2026-12-29T11:16:31.561Z  INFO 8012 --- [shop] [           main] b.w.c.s.WebApplicationContextInitializer : Root WebApplicationContext: initialization completed in 798 ms
2026-12-29T11:16:31.904Z  INFO 8012 --- [shop] [           main] o.s.boot.tomcat.TomcatWebServer          : Tomcat started on port 20616 (http) with context path '/'
2026-12-29T11:16:31.917Z  INFO 8012 --- [shop] [           main] shop.ShopApplication                     : Started ShopApplication in 1.49 seconds (process running for 1.792)
2026-12-29T11:16:31.939Z  INFO 8012 --- [shop] [ionShutdownHook] o.s.boot.tomcat.GracefulShutdown         : Commencing graceful shutdown. Waiting for active requests to complete
2026-12-29T11:16:31.944Z  INFO 8012 --- [shop] [tomcat-shutdown] o.s.boot.tomcat.GracefulShutdown         : Graceful shutdown complete
````
