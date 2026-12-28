// Oopsdex example: Java turns data from a visitor into objects
//
// Open this file in VS Code with the Oopsdex extension. The ObjectInputStream
// line below is underlined. Move the mouse over it to read why: crafted bytes
// can make Java run code while it builds the objects.

package com.example.orders;

import jakarta.servlet.http.HttpServlet;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import java.io.IOException;
import java.io.ObjectInputStream;

public class OrderServlet extends HttpServlet {

    @Override
    protected void doPost(HttpServletRequest request, HttpServletResponse response) throws IOException {
        try {
            var order = new ObjectInputStream(request.getInputStream()).readObject();
            response.getWriter().println("Received " + order);
        } catch (ClassNotFoundException e) {
            response.sendError(HttpServletResponse.SC_BAD_REQUEST);
        }
    }
}
