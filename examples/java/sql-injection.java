// Oopsdex example: A Java variable is put directly into an SQL query
//
// Open this file in VS Code with the Oopsdex extension. The executeQuery line
// below is underlined. Move the mouse over it to read why: an id like
// "1 OR 1=1" changes what the query does.

package com.example.users;

import java.sql.Connection;
import java.sql.ResultSet;
import java.sql.SQLException;
import java.sql.Statement;
import javax.sql.DataSource;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;

@RestController
public class UserController {
    private final DataSource dataSource;

    public UserController(DataSource dataSource) {
        this.dataSource = dataSource;
    }

    @GetMapping("/user")
    public String user(@RequestParam String id) throws SQLException {
        try (Connection connection = dataSource.getConnection();
             Statement statement = connection.createStatement()) {
            ResultSet rows = statement.executeQuery("SELECT name FROM users WHERE id = " + id);
            return rows.next() ? rows.getString("name") : "not found";
        }
    }
}
