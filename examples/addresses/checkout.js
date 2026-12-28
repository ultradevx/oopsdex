// A small shop backend that talks to other services.
// Run `oopsdex watch examples/addresses` to see every address it talks to.

const express = require("express");
const app = express();

app.post("/checkout", async (req, res) => {
  // Payment
  const payment = await fetch("https://api.stripe.com/v1/payment_intents", { method: "POST" });

  // Email to the customer
  await fetch("https://api.sendgrid.com/v3/mail/send", { method: "POST" });

  // A product description written by AI
  await fetch("https://api.openai.com/v1/chat/completions", { method: "POST" });

  // A public API that is still called without encryption
  await fetch("http://api.open-notify.org/iss-now.json");

  // The address is put together while the app runs, so nobody can read it here
  await fetch(`https://${process.env.BUCKET}.s3.amazonaws.com/receipts`);

  res.json({ ok: payment.ok });
});

app.listen(3000);
