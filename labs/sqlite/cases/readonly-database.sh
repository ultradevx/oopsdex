entry=sqlite/readonly-database

cause() {
  write shop/order.mjs <<'E'
  import { DatabaseSync } from "node:sqlite";

  const db = new DatabaseSync("shop/shop.db");
  db.exec("INSERT INTO orders (product) VALUES ('Hat')");
  console.log(db.prepare("SELECT product FROM orders").all().map((order) => order.product));
E
  chmod -R a-w shop # like after copying it from a backup
}

try() {
  node shop/order.mjs
}

fix_1_2() {
  chmod u+w shop/shop.db
  # That isn't enough yet, because the folder is write protected too.
  { node shop/order.mjs 2>&1 || true; } | grep 'attempt to write a readonly database'
  chmod u+w shop
}
