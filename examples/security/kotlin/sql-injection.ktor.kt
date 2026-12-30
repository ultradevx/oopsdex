// Oopsdex example: A Kotlin variable is put directly into an SQL query (Ktor)
//
// Open this file in VS Code with the Oopsdex extension. The executeQuery line
// below is underlined. Move the mouse over it to read why:
// a name like "x' OR 1=1--" changes the query and returns every user.

import io.ktor.server.response.respondText
import io.ktor.server.routing.Route
import io.ktor.server.routing.get
import java.sql.Connection

fun Route.users(connection: Connection) {
    get("/user") {
        val name = call.request.queryParameters["name"]
        val statement = connection.createStatement()
        val result = statement.executeQuery("SELECT * FROM users WHERE name = '$name'")
        call.respondText(if (result.next()) "found" else "not found")
    }
}
