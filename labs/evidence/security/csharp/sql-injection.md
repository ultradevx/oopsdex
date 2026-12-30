# A C# variable is put directly into an SQL query

Tested on 2026-12-30 with .NET SDK 11.0.101, Microsoft.Data.Sqlite 11.0.1.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
write Program.cs <<'E'
using Microsoft.Data.Sqlite;

using var db = new SqliteConnection("Data Source=:memory:");
db.Open();
var start = db.CreateCommand();
start.CommandText = """
    CREATE TABLE users (name TEXT, email TEXT);
    INSERT INTO users VALUES ('Ana', 'ana@example.com'), ('Boss', 'secret-boss@example.com');
    """;
start.ExecuteNonQuery();

var app = WebApplication.Create(args);
app.MapGet("/users", (string name) =>
{
    var command = db.CreateCommand();
    command.CommandText = $"SELECT email FROM users WHERE name = '{name}'";
    using var rows = command.ExecuteReader();
    var emails = new List<string>();
    while (rows.Read()) emails.Add(rows.GetString(0));
    return emails;
});
app.Run();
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
Build succeeded.
    0 Warning(s)
    0 Error(s)
Time Elapsed 00:00:01.36
["ana@example.com","secret-boss@example.com"]
````

## 3. What Oopsdex finds
````text
Program.cs:16
  command.CommandText = $"SELECT email FROM users WHERE name = '{name}'";
````

## 4. Step 1 of the fix

> 1. Write a name with `@` in the query, and pass the value separately:
>    ```csharp
>    var command = new SqlCommand("SELECT * FROM users WHERE id = @id", connection);
>    command.Parameters.AddWithValue("@id", id);
>    ```

````sh
sed -i "s/CommandText = \$\"SELECT.*/CommandText = \"SELECT email FROM users WHERE name = @name\";\n    command.Parameters.AddWithValue(\"@name\", name);/" Program.cs
````

Ran with .NET SDK 11.0.101, Microsoft.Data.Sqlite 11.0.1.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
Build succeeded.
    0 Warning(s)
    0 Error(s)
Time Elapsed 00:00:01.39
[]
````
