// Oopsdex example: Text is run as JavaScript code
//
// Open this file in VS Code with the Oopsdex extension. The eval line below is
// underlined. Move the mouse over it to read why.

const express = require("express");

const app = express();
app.use(express.json());

// A small calculator: the visitor sends a formula like "12 * 4 + 3".
app.post("/calculate", (req, res) => {
  try {
    const total = eval(req.body.formula);
    res.json({ total });
  } catch (error) {
    res.status(400).json({ error: "This formula is not valid" });
  }
});

app.listen(3000);
