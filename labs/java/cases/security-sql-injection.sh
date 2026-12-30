entry=security/java/sql-injection

unsafe() {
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
}

works() {
  start_shop
  page '/users?name=Ana' | shows ana@example.com
}

attack() {
  start_shop
  # Search for: x' or '1'='1
  page "/users?name=x'+or+'1'='1" | shows secret-boss@example.com
}

safe_1() {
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
}

safe_2() {
  sed -i "s/queryForList(.*/queryForList(\"SELECT email FROM users WHERE name = ?\", name);/" src/main/java/shop/Users.java
}
