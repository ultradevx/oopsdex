entry=security/csharp/sql-injection

unsafe() {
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
  sed -i "s/CommandText = \$\"SELECT.*/CommandText = \"SELECT email FROM users WHERE name = @name\";\n    command.Parameters.AddWithValue(\"@name\", name);/" Program.cs
}
