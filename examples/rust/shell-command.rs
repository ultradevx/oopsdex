// Oopsdex example: Rust runs a command through a shell
//
// Open this file in VS Code with the Oopsdex extension. The Command::new("sh")
// line below is underlined. Move the mouse over it to read why. A host name like
// "example.com; rm -rf ~" runs a second command.

use std::io;
use std::process::Command;

fn ping(host: &str) -> io::Result<String> {
    let command = format!("ping -c 1 {host}");
    let out = Command::new("sh").arg("-c").arg(command).output()?;
    Ok(String::from_utf8_lossy(&out.stdout).into_owned())
}

fn main() -> io::Result<()> {
    let host = std::env::args().nth(1).unwrap_or_default();
    println!("{}", ping(&host)?);
    Ok(())
}
