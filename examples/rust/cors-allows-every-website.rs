// Oopsdex example: Every website may use this Rust API from a browser
//
// Open this file in VS Code with the Oopsdex extension. The CorsLayer::permissive
// line below is underlined. Move the mouse over it to read why. Any website a
// signed-in user visits can call this API with the user's browser.

use axum::{routing::get, Json, Router};
use serde_json::{json, Value};
use tower_http::cors::CorsLayer;

async fn profile() -> Json<Value> {
    Json(json!({ "name": "Ada" }))
}

#[tokio::main]
async fn main() {
    let app = Router::new()
        .route("/profile", get(profile))
        .layer(CorsLayer::permissive());

    let listener = tokio::net::TcpListener::bind("0.0.0.0:3000").await.unwrap();
    axum::serve(listener, app).await.unwrap();
}
