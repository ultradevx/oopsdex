// Oopsdex example: Rust doesn't check who it is talking to
//
// Open this file in VS Code with the Oopsdex extension. The
// danger_accept_invalid_certs line below is underlined. Move the mouse over it to
// read why. Anyone on the network can pretend to be the server.
// With "Fix it" (Ctrl+. or Cmd+. on a Mac), Oopsdex changes true to false.

use reqwest::Client;

async fn fetch_prices(url: &str) -> reqwest::Result<String> {
    let client = Client::builder()
        .danger_accept_invalid_certs(true)
        .build()?;
    client.get(url).send().await?.text().await
}

#[tokio::main]
async fn main() -> reqwest::Result<()> {
    let body = fetch_prices("https://prices.example.com/today").await?;
    println!("{body}");
    Ok(())
}
