// Oopsdex example: A visitor may be able to choose which file Node.js opens
//
// Open this file in VS Code with the Oopsdex extension. The res.sendFile line below
// is underlined. Move the mouse over it to read why.

const express = require("express");
const path = require("path");

const app = express();

// Sends a file to download, for example /download?name=price-list.pdf
app.get("/download", (req, res) => {
  if (!req.query.name) {
    return res.status(400).send("Which file do you want?");
  }
  res.sendFile(path.join(__dirname, "files", req.query.name));
});

app.listen(3000);
