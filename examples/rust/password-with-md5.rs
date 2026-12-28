// Oopsdex example: Rust saves passwords with md5 or sha1
//
// Open this file in VS Code with the Oopsdex extension. The md5::compute line
// below is underlined. Move the mouse over it to read why. An md5 hash can be
// guessed very fast, so stolen hashes give away the passwords.

use actix_web::{post, web, HttpResponse};
use serde::Deserialize;

#[derive(Deserialize)]
struct SignUp {
    email: String,
    password: String,
}

#[post("/sign-up")]
async fn sign_up(form: web::Json<SignUp>) -> HttpResponse {
    let password = form.password.as_bytes();
    let hash = md5::compute(password);
    save_user(&form.email, &format!("{:x}", hash));
    HttpResponse::Created().finish()
}

fn save_user(_email: &str, _hash: &str) {}
