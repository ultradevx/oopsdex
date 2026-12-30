# A Java variable is put directly into an SQL query

Tested on 2026-12-30 with Java 25.0.5.1.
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

## 4. Step 1 of the fix

> 1. Write `?` in the query, and pass the value separately:
>    ```java
>    var query = connection.prepareStatement("SELECT * FROM users WHERE id = ?");
>    query.setLong(1, id);
>    var result = query.executeQuery();
>    ```
>    `prepareStatement` alone doesn't help if the variable is still in the text.

````sh
write src/main/java/shop/Users.java <<'E'
package shop;

import java.util.ArrayList;
import java.util.List;
import javax.sql.DataSource;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RestController;

@RestController
class Users {
    private final DataSource database;

    Users(DataSource database) {
        this.database = database;
    }

    @GetMapping("/users")
    List<?> users(String name) throws Exception {
        try (var connection = database.getConnection()) {
            var query = connection.prepareStatement("SELECT email FROM users WHERE name = ?");
            query.setString(1, name);
            var result = query.executeQuery();
            var emails = new ArrayList<String>();
            while (result.next()) emails.add(result.getString("email"));
            return emails;
        }
    }
}
E
````

Ran with Java 25.0.5.1.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
[]
````

## 5. Step 2 of the fix

> 2. In Spring: `jdbc.queryForList("SELECT * FROM users WHERE id = ?", id)`

````sh
sed -i "s/queryForList(.*/queryForList(\"SELECT email FROM users WHERE name = ?\", name);/" src/main/java/shop/Users.java
````

Ran with Java 25.0.5.1.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
[]
````
