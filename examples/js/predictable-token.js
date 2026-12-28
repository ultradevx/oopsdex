// Oopsdex example: JavaScript makes a password or token with Math.random
//
// Open this file in VS Code with the Oopsdex extension. The line with Math.random
// below is underlined. Move the mouse over it to read why.

const express = require("express");

const app = express();
app.use(express.json());

// Sends a link to set a new password to the visitor's email address.
app.post("/forgot-password", async (req, res) => {
  const user = await findUserByEmail(String(req.body.email));
  if (user) {
    const resetToken = Math.random().toString(36).slice(2);
    await saveResetToken(user.id, resetToken);
    await sendResetEmail(user.email, resetToken);
  }
  res.json({ message: "If this address is known, we have sent you an email." });
});

app.listen(3000);
