// Oopsdex example: Node.js doesn't check who it is talking to
//
// Open this file in VS Code with the Oopsdex extension. The https.Agent line below
// is underlined. Move the mouse over it to read why, or press Ctrl+. (Cmd+. on a Mac)
// and choose "Fix it": Oopsdex changes rejectUnauthorized from false to true.

const https = require("https");

const agent = new https.Agent({ rejectUnauthorized: false });

// Asks the warehouse how many of a product are still in stock.
function loadStock(productId) {
  return new Promise((resolve, reject) => {
    const options = { host: "warehouse.example.com", path: `/stock/${productId}`, agent };
    https.get(options, (answer) => {
      let body = "";
      answer.on("data", (part) => (body += part));
      answer.on("end", () => resolve(JSON.parse(body)));
    }).on("error", reject);
  });
}

module.exports = { loadStock };
