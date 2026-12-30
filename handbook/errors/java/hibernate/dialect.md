---
title: Hibernate couldn't ask the database what it is
match:
  - 'Unable to determine Dialect without JDBC metadata'
  - 'Access to DialectResolutionInfo cannot be null when ''hibernate\.dialect'' not set'
example:
  - 'org.hibernate.HibernateException: Unable to determine Dialect without JDBC metadata'
  - 'org.hibernate.HibernateException: Access to DialectResolutionInfo cannot be null when ''hibernate.dialect'' not set'
links:
  - https://docs.spring.io/spring-boot/reference/data/sql.html
  - https://docs.hibernate.org/orm/current/userguide/html_single/
---

## Cause
Each database speaks SQL a little differently. Hibernate asks the database which one it
is.
Here it got no answer, because the connection failed. So this is mostly not about the
"dialect" at all.

## Fix
1. Look further up and down in the log for the real reason, like `Connection refused`,
   `Access denied` or `Unknown database`. Fix that, and this message is gone too.
2. Is the database running? Then check the address, name and password. In Spring Boot,
   they are in `application.properties`:
   ```properties
   spring.datasource.url=jdbc:mysql://localhost:3306/shop
   spring.datasource.username=shop
   spring.datasource.password=${DB_PASSWORD}
   ```
3. In Docker, use the name of the service instead of `localhost`. The database may also
   need some seconds to start. Give it a `healthcheck`, and wait for it with `depends_on`.
4. Without Spring, check that Hibernate gets `jakarta.persistence.jdbc.url`.

Don't just set `hibernate.dialect`, as many answers say. The program then starts without a
database, and fails at the first query.
