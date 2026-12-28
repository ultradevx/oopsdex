// Oopsdex example: The secret for login tokens is written in the code
//
// Open this file in VS Code with the Oopsdex extension. The jwt.sign line
// below is underlined. Move the mouse over it to read why.

const express = require("express");
const jwt = require("jsonwebtoken");
const { findUser } = require("./users");

const app = express();
app.use(express.json());

app.post("/login", async (req, res) => {
  const user = await findUser(req.body.email, req.body.password);
  if (!user) {
    return res.status(401).json({ error: "Wrong email or password" });
  }
  const token = jwt.sign({ id: user.id }, "mysecret");
  res.json({ token });
});

app.listen(3000);
