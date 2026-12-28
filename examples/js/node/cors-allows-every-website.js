// Oopsdex example: Every website may use this API in the visitor's name
//
// Open this file in VS Code with the Oopsdex extension. The app.use(cors(...)) line
// below is underlined. Move the mouse over it to read why.

const cors = require("cors");
const express = require("express");
const session = require("express-session");

const app = express();

app.use(cors({ origin: true, credentials: true }));
app.use(session({ secret: process.env.SESSION_SECRET, resave: false, saveUninitialized: false }));

app.get("/api/orders", async (req, res) => {
  if (!req.session.userId) {
    return res.status(401).json({ error: "Please log in" });
  }
  const orders = await loadOrders(req.session.userId);
  res.json(orders);
});

app.listen(3000);
