// Oopsdex example: A password is written in the code
//
// Open this file in VS Code with the Oopsdex extension. The password line
// below is underlined. Move the mouse over it to read why.

const mysql = require("mysql2");

const db = mysql.createConnection({
  host: "db",
  user: "root",
  password: "Winter2024!",
  database: "shop",
});

function listProducts(callback) {
  db.query("SELECT id, name, price FROM products", callback);
}

module.exports = { listProducts };
