// Oopsdex example: A Rust variable is put directly into an SQL query (Diesel)
//
// Open this file in VS Code with the Oopsdex extension. The sql_query line
// below is underlined. Move the mouse over it to read why:
// a name like "x' OR 1=1--" changes the query and returns every user.

use diesel::prelude::*;
use diesel::sql_query;
use diesel::sqlite::SqliteConnection;

#[derive(QueryableByName)]
struct User {
    #[diesel(sql_type = diesel::sql_types::Text)]
    name: String,
}

fn find_user(connection: &mut SqliteConnection, name: &str) -> QueryResult<Vec<User>> {
    sql_query(format!("SELECT name FROM users WHERE name = '{name}'")).load(connection)
}
