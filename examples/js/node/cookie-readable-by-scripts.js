// Oopsdex example: Scripts in the browser can read this cookie
//
// Open this file in VS Code with the Oopsdex extension. The res.cookie line below
// is underlined. Move the mouse over it to read why.

const crypto = require("crypto");
const express = require("express");

const app = express();
app.use(express.json());

const sessions = new Map();

app.post("/login", async (req, res) => {
  const user = await checkLogin(req.body);
  if (!user) {
    return res.status(401).json({ error: "Wrong email or password" });
  }
  const id = crypto.randomBytes(32).toString("hex");
  sessions.set(id, user.id);
  res.cookie('session', id, { httpOnly: false });
  res.json({ name: user.name });
});

app.listen(3000);
