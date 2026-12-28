// Oopsdex example: Rust code skips a safety check
//
// Open this file in VS Code with the Oopsdex extension. The get_unchecked line
// below is underlined. Move the mouse over it to read why. If index is too big,
// the program reads memory that is not part of the list.

fn pick_color(colors: &[&'static str], index: usize) -> &'static str {
    let first = unsafe { colors.get_unchecked(index) };
    first
}

fn main() {
    let colors = ["red", "green", "blue"];
    let index: usize = std::env::args()
        .nth(1)
        .and_then(|arg| arg.parse().ok())
        .unwrap_or(0);
    println!("{}", pick_color(&colors, index));
}
