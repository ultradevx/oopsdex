// Oopsdex example: A Rust variable is put directly into an SQL query (rusqlite)
//
// Open this file in VS Code with the Oopsdex extension. The execute line
// below is underlined. Move the mouse over it to read why:
// a name like "x' OR 1=1--" changes which rows the statement deletes.

use rusqlite::{Connection, Result};

fn delete_user(connection: &Connection, name: &str) -> Result<usize> {
    connection.execute(&format!("DELETE FROM users WHERE name = '{name}'"), [])
}
