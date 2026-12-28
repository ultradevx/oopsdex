// Oopsdex example: A visitor may be able to change a MongoDB filter (NoSQL injection)
//
// Open this file in VS Code with the Oopsdex extension. The line with find(req.query)
// below is underlined. Move the mouse over it to read why.

const express = require("express");
const { MongoClient } = require("mongodb");

const app = express();
const client = new MongoClient(process.env.MONGODB_URL);
const db = client.db("blog");

// Lists the posts of the blog, for example /posts?author=anna
app.get("/posts", async (req, res) => {
  const posts = await db.collection("posts").find(req.query).toArray();
  res.json(posts);
});

client.connect().then(() => app.listen(3000));
