// Oopsdex example: A visitor may choose which address Node.js opens (SSRF)
//
// Open this file in VS Code with the Oopsdex extension. The fetch line below is
// underlined. Move the mouse over it to read why.

const express = require("express");

const app = express();

// Shows a short preview of a link that a visitor pastes into the chat.
app.get("/link-preview", async (req, res) => {
  try {
    const answer = await fetch(req.query.url);
    const page = await answer.text();
    const title = /<title>([^<]*)<\/title>/i.exec(page);
    res.json({ title: title ? title[1] : null });
  } catch (error) {
    res.status(502).json({ error: "Could not load the page" });
  }
});

app.listen(3000);
