// Oopsdex example: A JavaScript variable is put directly into an SQL query
//
// Open this file in VS Code with the Oopsdex extension. The db.query line below is
// underlined. Move the mouse over it to read why.

const express = require("express");
const { Pool } = require("pg");

const app = express();
const db = new Pool(); // reads the connection settings from the PG* variables

app.get("/users/:id", async (req, res) => {
  const id = req.params.id;
  const rows = await db.query(`SELECT * FROM users WHERE id = ${id}`);
  if (rows.rows.length === 0) {
    return res.status(404).json({ error: "No such user" });
  }
  res.json(rows.rows[0]);
});

app.listen(3000);
