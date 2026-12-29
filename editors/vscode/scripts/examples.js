// Writes examples.json, the list for "Open an example", from examples/security:
//   npm run examples
// npx vsce package runs it too. One file, because vsce refuses to package a file like .env.
"use strict";

const fs = require("node:fs");
const path = require("node:path");
const oopsdex = require("../oopsdex");

const folder = path.join(__dirname, "..", "..", "..", "examples", "security");
const examples = oopsdex.parseExamples(fs.readFileSync(path.join(folder, "README.md"), "utf8"))
  .map((e) => ({ ...e, text: fs.readFileSync(path.join(folder, e.file), "utf8") }));
fs.writeFileSync(path.join(__dirname, "..", "examples.json"), JSON.stringify(examples, null, 1) + "\n");
console.log(`examples.json has ${examples.length} examples.`);
