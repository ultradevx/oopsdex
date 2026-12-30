---
title: Java can't reach MySQL
match: 'CommunicationsException: Communications link failure'
example: 'com.mysql.cj.jdbc.exceptions.CommunicationsException: Communications link failure'
links:
  - https://dev.mysql.com/doc/connector-j/en/connector-j-usagenotes-troubleshooting.html
  - https://dev.mysql.com/doc/refman/8.4/en/can-not-connect-to-server.html
---

## Cause
Your Java program wanted to talk to MySQL, but the connection failed or was cut off. The
password isn't the problem. That would be `Access denied`.

## Fix
1. Find the last `Caused by:` in the log. It says more:
   - `Connection refused`: nothing listens on this port. See step 2.
   - `UnknownHostException`: the name of the host is wrong.
   - `Connect timed out`: a firewall is in between, or the address is wrong.
2. Is MySQL running? `sudo systemctl status mysql`
   Then compare host and port with the address in your settings:
   `jdbc:mysql://localhost:3306/shop`
3. In Docker, `localhost` is the container itself. Use the name of the service, like
   `jdbc:mysql://db:3306/shop`. MySQL also needs some seconds for its first start. Give it
   a `healthcheck`, and wait for it with `depends_on`.
4. If it only happens after a long pause, MySQL closed the connection because nobody used
   it. Use a pool like HikariCP (Spring Boot has it), and set its `maxLifetime` shorter
   than `wait_timeout` in MySQL.
5. If it says something about `SSL` or `TLS`, the driver is often too old. Update
   `mysql-connector-j`.

Don't open port 3306 to the whole internet. Allow only the computer of your program.
