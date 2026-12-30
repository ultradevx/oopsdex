entry=js/node/require-in-module

cause() {
  # Old code in a project with "type": "module".
  echo 'Open until 18:00' >hours.txt
  write hours.js <<'E'
  const fs = require("node:fs");
  const path = require("node:path");

  const hours = fs.readFileSync(path.join(__dirname, "hours.txt"), "utf8");
  console.log(hours);
  module.exports = hours;
E
  npm pkg set scripts.hours='node hours.js'
}

try() {
  npm run hours
}

works() {
  npm run hours | shows "Open until 18:00"
}

# With only one of the two steps, there is still an error. Node.js got import.meta.dirname in 20.11
# and in 21.2.
row_1_2="Node.js 20.10.0 20.11.0 21.1.0 21.2.0 newest"
fix_1_2() {
  write hours.js <<'E'
  import fs from "node:fs";
  import path from "node:path";

  const hours = fs.readFileSync(path.join(import.meta.dirname, "hours.txt"), "utf8");
  console.log(hours);
  export default hours;
E
}

fix_3() {
  mv hours.js hours.cjs
  npm pkg set scripts.hours='node hours.cjs'
}
