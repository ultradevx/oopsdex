# Another program already uses the port of the Spring Boot app

Tested on 2026-12-29 with Java 25.0.5.1, Spring Boot 4.2.1.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
build_shop
cp target/shop-0.0.1-SNAPSHOT.jar earlier.jar
````

## 2. Run the app
````sh
# The app from before still runs.
serve java -jar earlier.jar
starts
````

It fails with the real error:
````text
2026-12-29T11:16:37.534Z  INFO 8434 --- [shop] [           main] shop.ShopApplication                     : Starting ShopApplication v0.0.1-SNAPSHOT using Java 25.0.5.1 with PID 8434 (/app/target/shop-0.0.1-SNAPSHOT.jar 
2026-12-29T11:16:37.538Z  INFO 8434 --- [shop] [           main] shop.ShopApplication                     : No active profile set, falling back to 1 default profile: "default"
2026-12-29T11:16:38.318Z  INFO 8434 --- [shop] [           main] o.s.boot.tomcat.TomcatWebServer          : Tomcat initialized with port 20618 (http)
2026-12-29T11:16:38.329Z  INFO 8434 --- [shop] [           main] o.apache.catalina.core.StandardService   : Starting service [Tomcat]
2026-12-29T11:16:38.329Z  INFO 8434 --- [shop] [           main] o.apache.catalina.core.StandardEngine    : Starting Servlet engine: [Apache Tomcat/11.0.30]
2026-12-29T11:16:38.345Z  INFO 8434 --- [shop] [           main] b.w.c.s.WebApplicationContextInitializer : Root WebApplicationContext: initialization completed in 759 ms
2026-12-29T11:16:38.612Z  WARN 8434 --- [shop] [           main] ConfigServletWebServerApplicationContext : Exception encountered during context initialization - cancelling refresh attempt: org.springframework.context.Ap
2026-12-29T11:16:38.621Z  INFO 8434 --- [shop] [           main] .s.b.a.l.ConditionEvaluationReportLogger : 
Error starting ApplicationContext. To display the condition evaluation report re-run your application with 'debug' enabled.
2026-12-29T11:16:38.630Z ERROR 8434 --- [shop] [           main] o.s.b.d.LoggingFailureAnalysisReporter   : 
***************************
APPLICATION FAILED TO START
***************************
Description:
Web server failed to start. Port 20618 was already in use.
Action:
Identify and stop the process that's listening on port 20618 or configure this application to listen on another port.
````

## 3. What Oopsdex says
````text
❌ Another program already uses the port of the Spring Boot app
   Web server failed to start. Port 20618 was already in use.
````

## 4. Apply the fix
````sh
sed -i "s/^server.port=.*/server.port=$((PORT + 1))/" src/main/resources/application.properties
build_shop
````

## 5. Run it again
The error is gone:
````text
2026-12-29T11:16:43.555Z  INFO 8753 --- [shop] [           main] shop.ShopApplication                     : Starting ShopApplication v0.0.1-SNAPSHOT using Java 25.0.5.1 with PID 8753 (/app/target/shop-0.0.1-SNAPSHOT.jar 
2026-12-29T11:16:43.559Z  INFO 8753 --- [shop] [           main] shop.ShopApplication                     : No active profile set, falling back to 1 default profile: "default"
2026-12-29T11:16:44.369Z  INFO 8753 --- [shop] [           main] o.s.boot.tomcat.TomcatWebServer          : Tomcat initialized with port 20619 (http)
2026-12-29T11:16:44.379Z  INFO 8753 --- [shop] [           main] o.apache.catalina.core.StandardService   : Starting service [Tomcat]
2026-12-29T11:16:44.379Z  INFO 8753 --- [shop] [           main] o.apache.catalina.core.StandardEngine    : Starting Servlet engine: [Apache Tomcat/11.0.30]
2026-12-29T11:16:44.396Z  INFO 8753 --- [shop] [           main] b.w.c.s.WebApplicationContextInitializer : Root WebApplicationContext: initialization completed in 781 ms
2026-12-29T11:16:44.725Z  INFO 8753 --- [shop] [           main] o.s.boot.tomcat.TomcatWebServer          : Tomcat started on port 20619 (http) with context path '/'
2026-12-29T11:16:44.738Z  INFO 8753 --- [shop] [           main] shop.ShopApplication                     : Started ShopApplication in 1.465 seconds (process running for 1.766)
2026-12-29T11:16:44.786Z  INFO 8753 --- [shop] [ionShutdownHook] o.s.boot.tomcat.GracefulShutdown         : Commencing graceful shutdown. Waiting for active requests to complete
2026-12-29T11:16:44.790Z  INFO 8753 --- [shop] [tomcat-shutdown] o.s.boot.tomcat.GracefulShutdown         : Graceful shutdown complete
````
