// Oopsdex example: The app doesn't check who its MongoDB server is
//
// Open this file in VS Code with the Oopsdex extension. The mongoose.connect
// line below is underlined. Move the mouse over it to read why, or press
// Ctrl+. (Cmd+. on a Mac) and choose "Fix it": Oopsdex changes
// tlsAllowInvalidCertificates from true to false.

const mongoose = require("mongoose");

const url = process.env.MONGODB_URL;

async function start() {
  mongoose.connect(url, { tlsAllowInvalidCertificates: true });
  mongoose.connection.on("connected", () => {
    console.log("Connected to MongoDB");
  });
  mongoose.connection.on("error", (err) => {
    console.error("MongoDB error:", err.message);
  });
}

start();
