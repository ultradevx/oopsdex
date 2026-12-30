// Oopsdex example: A Java variable is put directly into an SQL query (Java servlet)
//
// Open this file in VS Code with the Oopsdex extension. The executeQuery line
// below is underlined. Move the mouse over it to read why:
// an id like "1 OR 1=1" changes what the query does.

package com.example.users;

import jakarta.servlet.http.HttpServlet;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import java.sql.Connection;
import java.sql.Statement;
import javax.sql.DataSource;

public class UserServlet extends HttpServlet {
    private DataSource dataSource;

    protected void doGet(HttpServletRequest request, HttpServletResponse response) {
        String id = request.getParameter("id");
        try (Connection connection = dataSource.getConnection();
             Statement statement = connection.createStatement()) {
            statement.executeQuery("SELECT * FROM users WHERE id = " + id);
        } catch (java.sql.SQLException e) {
            response.setStatus(500);
        }
    }
}
