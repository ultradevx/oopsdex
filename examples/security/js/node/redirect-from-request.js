// Oopsdex example: An Express redirect goes to an address from the request
//
// Open this file in VS Code with the Oopsdex extension. The res.redirect line below
// is underlined. Move the mouse over it to read why.

const express = require("express");

const app = express();
app.use(express.urlencoded({ extended: false }));

// After the login, the visitor goes back to the page they came from,
// for example /login?next=/orders
app.post("/login", async (req, res) => {
  const user = await checkLogin(req.body);
  if (!user) {
    return res.status(401).send("Wrong email or password");
  }
  req.session.userId = user.id;
  res.redirect(req.query.next);
});

app.listen(3000);
