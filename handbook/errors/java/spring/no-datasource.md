---
title: Spring Boot doesn't know which database to use
match: 'Failed to configure a DataSource: ''url'' attribute is not specified'
example: 'Failed to configure a DataSource: ''url'' attribute is not specified and no embedded datasource could be configured.'
links:
  - https://docs.spring.io/spring-boot/reference/data/sql.html
  - https://docs.spring.io/spring-boot/reference/features/external-config.html
---

## Cause
Your project has a library for databases, like `spring-boot-starter-data-jpa`. So Spring
Boot wants to connect to one, but no setting says where it is.

## Fix
1. Write the address in `src/main/resources/application.properties`:
   ```properties
   spring.datasource.url=jdbc:mysql://localhost:3306/shop
   spring.datasource.username=shop
   spring.datasource.password=${DB_PASSWORD}
   ```
   The last line takes the password from the environment, so it isn't in Git.
2. Add the driver of your database too, like `com.mysql:mysql-connector-j`.
3. If the settings are already there, check that they are read:
   - The file is in `src/main/resources`, and its name is spelled right.
   - Settings in `application-dev.properties` only count with the profile `dev`:
     `--spring.profiles.active=dev`
   - In YAML, `url` stands below `datasource`, and that below `spring`.
4. Only trying something out? Add the library `com.h2database:h2`. It's a small database
   in memory, and everything in it is gone when the program stops.
5. If you don't need a database at all, remove the library for it.

`exclude = DataSourceAutoConfiguration.class` also stops the message. But everything that
does need the database then fails later.
