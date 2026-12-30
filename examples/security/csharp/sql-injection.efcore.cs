// Oopsdex example: A C# variable is put directly into an SQL query (Entity Framework)
//
// Open this file in VS Code with the Oopsdex extension. The FromSqlRaw line
// below is underlined. Move the mouse over it to read why:
// a name like "x' OR 1=1--" changes the query and returns every user.

using Microsoft.AspNetCore.Mvc;
using Microsoft.EntityFrameworkCore;

[ApiController]
[Route("users")]
public class UsersController : ControllerBase
{
    private readonly AppContext db;

    public UsersController(AppContext db) => this.db = db;

    [HttpGet]
    public IActionResult Find(string name)
    {
        var users = db.Users.FromSqlRaw($"SELECT * FROM Users WHERE Name = '{name}'").ToList();
        return Ok(users);
    }
}
