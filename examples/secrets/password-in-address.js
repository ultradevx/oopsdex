// Oopsdex example: The address of a database contains its password
//
// Open this file in VS Code with the Oopsdex extension. The mongoose.connect
// line below is underlined. Move the mouse over it to read why.

const mongoose = require("mongoose");

const orderSchema = new mongoose.Schema({
  customer: String,
  total: Number,
  paid: Boolean,
});

const Order = mongoose.model("Order", orderSchema);

async function start() {
  await mongoose.connect("mongodb+srv://ana:Winter2024@cluster0.ab1cd.mongodb.net/shop");
  const open = await Order.countDocuments({ paid: false });
  console.log(`${open} orders are not paid yet`);
}

start();
