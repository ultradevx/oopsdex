// Oopsdex example: A Rust variable is put directly into an SQL query
//
// Open this file in VS Code with the Oopsdex extension. The sqlx::query line
// below is underlined. Move the mouse over it to read why. A name like
// x' OR '1'='1 changes what the query does.

use axum::extract::{Path, State};
use axum::http::StatusCode;
use sqlx::{PgPool, Row};

async fn find_user(
    State(pool): State<PgPool>,
    Path(name): Path<String>,
) -> Result<String, StatusCode> {
    let row = sqlx::query(&format!("SELECT * FROM users WHERE name = '{name}'"))
        .fetch_one(&pool)
        .await
        .map_err(|_| StatusCode::NOT_FOUND)?;
    let email: String = row.get("email");
    Ok(email)
}
