// Oopsdex example: Node.js reads a login token without checking its signature
//
// Open this file in VS Code with the Oopsdex extension. The jwt.decode line below is
// underlined. Move the mouse over it to read why.

const express = require("express");
const jwt = require("jsonwebtoken");

const app = express();

// Finds out who is logged in before each request.
app.use((req, res, next) => {
  const user = jwt.decode(req.headers.authorization);
  if (!user) {
    return res.status(401).json({ error: "Please log in" });
  }
  req.user = user;
  next();
});

app.get("/api/profile", (req, res) => {
  res.json({ id: req.user.id, name: req.user.name });
});

app.listen(3000);
