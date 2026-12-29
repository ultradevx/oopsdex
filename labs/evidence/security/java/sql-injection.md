# A Java variable is put directly into an SQL query

Tested on 2026-12-29 with Java 25.0.5.1, Spring Boot 4.2.1.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
with_users
write src/main/java/shop/Users.java <<'E'
package shop;

import java.util.List;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RestController;

@RestController
class Users {
    private final JdbcTemplate jdbc;

    Users(JdbcTemplate jdbc) {
        this.jdbc = jdbc;
    }

    @GetMapping("/users")
    List<?> users(String name) {
        return jdbc.queryForList("SELECT email FROM users WHERE name = '" + name + "'");
    }
}
E
````

## 2. Attack it
````sh
start_shop
# Search for: x' or '1'='1
page "/users?name=x'+or+'1'='1" | shows secret-boss@example.com
````

The attack works:
````text
[{"EMAIL":"ana@example.com"},{"EMAIL":"secret-boss@example.com"}]
````

## 3. What Oopsdex finds
````text
src/main/java/shop/Users.java:18
  return jdbc.queryForList("SELECT email FROM users WHERE name = '" + name + "'");
````

## 4. The safe code
````sh
sed -i "s/queryForList(.*/queryForList(\"SELECT email FROM users WHERE name = ?\", name);/" src/main/java/shop/Users.java
````

## 5. Attack it again
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
[]
````
