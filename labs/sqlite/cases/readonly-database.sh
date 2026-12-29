entry=sqlite/readonly-database

cause() {
  write shop/order.mjs <<'E'
  import { DatabaseSync } from "node:sqlite";

  const db = new DatabaseSync("shop/shop.db");
  db.exec("INSERT INTO orders (product) VALUES ('Hat')");
  console.log(db.prepare("SELECT product FROM orders").all().map((order) => order.product));
E
  chmod a-w shop/shop.db # like after copying it from a backup
}

try() {
  node shop/order.mjs
}

fix() {
  ls -l shop/shop.db
  chmod u+w shop/shop.db
}
