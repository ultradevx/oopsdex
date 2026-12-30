# Another program already uses the port of the Spring Boot app

Tested on 2026-12-30 with Java 25.0.5.1, Spring Boot 4.2.1.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
build_shop
# The Spring Boot app from before still runs, in another terminal.
cp target/shop-0.0.1-SNAPSHOT.jar earlier.jar
java -jar earlier.jar >earlier.log 2>&1 &
echo $! >"$APP/../earlier.pid"
for _ in $(seq 150); do if answers; then return; fi; sleep 0.2; done
cat earlier.log
return 1
````

## 2. Run the app
````sh
starts
````

It fails with the real error:
````text
2026-12-30T22:25:11.997Z  INFO 12327 --- [shop] [           main] shop.ShopApplication                     : Starting ShopApplication v0.0.1-SNAPSHOT using Java 25.0.5.1 with PID 12327 (/app/target/shop-0.0.1-SNAPSHOT.ja
2026-12-30T22:25:12.001Z  INFO 12327 --- [shop] [           main] shop.ShopApplication                     : No active profile set, falling back to 1 default profile: "default"
2026-12-30T22:25:13.116Z  INFO 12327 --- [shop] [           main] o.s.boot.tomcat.TomcatWebServer          : Tomcat initialized with port 20618 (http)
2026-12-30T22:25:13.132Z  INFO 12327 --- [shop] [           main] o.apache.catalina.core.StandardService   : Starting service [Tomcat]
2026-12-30T22:25:13.132Z  INFO 12327 --- [shop] [           main] o.apache.catalina.core.StandardEngine    : Starting Servlet engine: [Apache Tomcat/11.0.30]
2026-12-30T22:25:13.155Z  INFO 12327 --- [shop] [           main] b.w.c.s.WebApplicationContextInitializer : Root WebApplicationContext: initialization completed in 1080 ms
2026-12-30T22:25:13.535Z  WARN 12327 --- [shop] [           main] ConfigServletWebServerApplicationContext : Exception encountered during context initialization - cancelling refresh attempt: org.springframework.context.A
2026-12-30T22:25:13.547Z  INFO 12327 --- [shop] [           main] .s.b.a.l.ConditionEvaluationReportLogger : 
Error starting ApplicationContext. To display the condition evaluation report re-run your application with 'debug' enabled.
2026-12-30T22:25:13.560Z ERROR 12327 --- [shop] [           main] o.s.b.d.LoggingFailureAnalysisReporter   : 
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

## 4. Steps 2 and 3 of the fix

> 2. If you can't find it, ask which program has the port. The number of the process is the
>    PID:
>    - Linux and macOS: `lsof -nP -iTCP:8080 -sTCP:LISTEN`
>    - Windows: `netstat -ano | findstr :8080`. The PID is at the end of the line.

> 3. Look at what it is before you stop it: `ps -p <PID>`, or on Windows
>    `tasklist /FI "PID eq <PID>"`. Then stop it:
>    - Linux and macOS: `kill <PID>`
>    - Windows: `taskkill /PID <PID> /F`

````sh
lsof -nP -iTCP:$PORT -sTCP:LISTEN
pid=$(lsof -nP -iTCP:$PORT -sTCP:LISTEN -t)
ps -p $pid -o pid,args | grep earlier.jar
kill $pid
# It needs a moment to stop.
while ps -p $pid >/dev/null; do sleep 0.1; done
````

Ran with Java 25.0.5.1, Spring Boot 4.2.1.
The error is gone:
````text
2026-12-30T22:25:02.602Z  INFO 11962 --- [shop] [           main] shop.ShopApplication                     : Starting ShopApplication v0.0.1-SNAPSHOT using Java 25.0.5.1 with PID 11962 (/app/target/shop-0.0.1-SNAPSHOT.ja
2026-12-30T22:25:02.611Z  INFO 11962 --- [shop] [           main] shop.ShopApplication                     : No active profile set, falling back to 1 default profile: "default"
2026-12-30T22:25:03.719Z  INFO 11962 --- [shop] [           main] o.s.boot.tomcat.TomcatWebServer          : Tomcat initialized with port 20618 (http)
2026-12-30T22:25:03.734Z  INFO 11962 --- [shop] [           main] o.apache.catalina.core.StandardService   : Starting service [Tomcat]
2026-12-30T22:25:03.734Z  INFO 11962 --- [shop] [           main] o.apache.catalina.core.StandardEngine    : Starting Servlet engine: [Apache Tomcat/11.0.30]
2026-12-30T22:25:03.757Z  INFO 11962 --- [shop] [           main] b.w.c.s.WebApplicationContextInitializer : Root WebApplicationContext: initialization completed in 1086 ms
2026-12-30T22:25:04.129Z  INFO 11962 --- [shop] [           main] o.s.boot.tomcat.TomcatWebServer          : Tomcat started on port 20618 (http) with context path '/'
2026-12-30T22:25:04.153Z  INFO 11962 --- [shop] [           main] shop.ShopApplication                     : Started ShopApplication in 1.961 seconds (process running for 2.414)
2026-12-30T22:25:04.237Z  INFO 11962 --- [shop] [ionShutdownHook] o.s.boot.tomcat.GracefulShutdown         : Commencing graceful shutdown. Waiting for active requests to complete
2026-12-30T22:25:04.242Z  INFO 11962 --- [shop] [tomcat-shutdown] o.s.boot.tomcat.GracefulShutdown         : Graceful shutdown complete
````

## 5. Step 4 of the fix

> 4. Or use another port. Write it into `src/main/resources/application.properties`:
>    ```
>    server.port=8081
>    ```
>    Only for one start: `java -jar app.jar --server.port=8081`

````sh
sed -i "s/^server.port=.*/server.port=$((PORT + 1))/" src/main/resources/application.properties
build_shop
````

Ran with Java 25.0.5.1, Spring Boot 4.2.1.
The error is gone:
````text
2026-12-30T22:25:17.760Z  INFO 12577 --- [shop] [           main] shop.ShopApplication                     : Starting ShopApplication v0.0.1-SNAPSHOT using Java 25.0.5.1 with PID 12577 (/app/target/shop-0.0.1-SNAPSHOT.ja
2026-12-30T22:25:17.764Z  INFO 12577 --- [shop] [           main] shop.ShopApplication                     : No active profile set, falling back to 1 default profile: "default"
2026-12-30T22:25:18.905Z  INFO 12577 --- [shop] [           main] o.s.boot.tomcat.TomcatWebServer          : Tomcat initialized with port 20619 (http)
2026-12-30T22:25:18.920Z  INFO 12577 --- [shop] [           main] o.apache.catalina.core.StandardService   : Starting service [Tomcat]
2026-12-30T22:25:18.920Z  INFO 12577 --- [shop] [           main] o.apache.catalina.core.StandardEngine    : Starting Servlet engine: [Apache Tomcat/11.0.30]
2026-12-30T22:25:18.944Z  INFO 12577 --- [shop] [           main] b.w.c.s.WebApplicationContextInitializer : Root WebApplicationContext: initialization completed in 1114 ms
2026-12-30T22:25:19.347Z  INFO 12577 --- [shop] [           main] o.s.boot.tomcat.TomcatWebServer          : Tomcat started on port 20619 (http) with context path '/'
2026-12-30T22:25:19.370Z  INFO 12577 --- [shop] [           main] shop.ShopApplication                     : Started ShopApplication in 2.001 seconds (process running for 2.445)
2026-12-30T22:25:19.431Z  INFO 12577 --- [shop] [ionShutdownHook] o.s.boot.tomcat.GracefulShutdown         : Commencing graceful shutdown. Waiting for active requests to complete
2026-12-30T22:25:19.436Z  INFO 12577 --- [shop] [tomcat-shutdown] o.s.boot.tomcat.GracefulShutdown         : Graceful shutdown complete
````
