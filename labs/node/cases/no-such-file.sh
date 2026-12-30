entry=js/node/no-such-file

cause() {
  # The file is next to the code, but the command runs in another folder.
  write shop/config.json <<'E'
  { "name": "The corner shop" }
E
  write shop/name.js <<'E'
  import fs from "node:fs";

  const file = "./config.json";
  console.log(JSON.parse(fs.readFileSync(file, "utf8")).name);
E
}

try() {
  node shop/name.js
}

works() {
  node shop/name.js | shows "The corner shop"
}

# Node.js got import.meta.dirname in 20.11 and in 21.2.
row_1="Node.js 20.10.0 20.11.0 21.1.0 21.2.0 newest"
fix_1() {
  sed -i -e '1i import path from "node:path";' \
    -e 's|^const file = .*|const file = path.join(import.meta.dirname, "config.json");|' shop/name.js
}
