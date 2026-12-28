// Oopsdex example: A JavaScript variable is put into a system command
//
// Open this file in VS Code with the Oopsdex extension. The exec line below is
// underlined. Move the mouse over it to read why.

const { exec } = require("child_process");
const express = require("express");

const app = express();

// Checks if a server answers, for example /ping?host=shop.example.com
app.get("/ping", (req, res) => {
  const host = req.query.host;
  exec(`ping -c 1 ${host}`, (error, output) => {
    if (error) {
      return res.status(502).send("The server does not answer");
    }
    res.type("text").send(output);
  });
});

app.listen(3000);
