// Oopsdex example: A C# variable is put directly into an SQL query
//
// Open this file in VS Code with the Oopsdex extension. The new SqlCommand line
// below is underlined. Move the mouse over it to read why: an id like
// "1 OR 1=1" changes what the query does.

using Microsoft.AspNetCore.Mvc;
using Microsoft.Data.SqlClient;

[ApiController]
[Route("users")]
public class UsersController : ControllerBase
{
    private readonly SqlConnection connection;

    public UsersController(SqlConnection connection) => this.connection = connection;

    [HttpGet("{id}")]
    public IActionResult Get(string id)
    {
        connection.Open();
        var command = new SqlCommand("SELECT name FROM users WHERE id = " + id, connection);
        var name = command.ExecuteScalar() as string;
        return name is null ? NotFound() : Ok(name);
    }
}
