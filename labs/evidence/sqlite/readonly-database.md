# SQLite may not write to the database file

Tested on 2026-12-29 with Python 3.15.3 with SQLite 3.46.1, Node.js 26.15.0 with SQLite 3.54.1.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write shop/order.mjs <<'E'
import { DatabaseSync } from "node:sqlite";

const db = new DatabaseSync("shop/shop.db");
db.exec("INSERT INTO orders (product) VALUES ('Hat')");
console.log(db.prepare("SELECT product FROM orders").all().map((order) => order.product));
E
chmod a-w shop/shop.db # like after copying it from a backup
````

## 2. Run the app
````sh
node shop/order.mjs
````

It fails with the real error:
````text
file:///app/shop/order.mjs:4
db.exec("INSERT INTO orders (product) VALUES ('Hat')");
   ^
Error: attempt to write a readonly database
    at file:///app/shop/order.mjs:4:4
    at #evaluateSync (node:internal/modules/esm/module_job:702:24)
    at ModuleJobSync.runSync (node:internal/modules/esm/module_job:717:43)
    at node:internal/modules/esm/loader:383:11
    at TracingChannel.traceSync (node:diagnostics_channel:557:14)
    at ModuleLoader.importForEntryPoint (node:internal/modules/esm/loader:372:21)
    at Module.executeUserEntryPoint [as runMain] (node:internal/modules/run_main:184:34)
    at node:internal/main/run_main_module:33:47 {
  code: 'ERR_SQLITE_ERROR',
  errcode: 8,
  errstr: 'attempt to write a readonly database'
}
Node.js v26.15.0
````

## 3. What Oopsdex says
````text
❌ SQLite may not write to the database file
   attempt to write a readonly database
````

## 4. Apply the fix
````sh
ls -l shop/shop.db
chmod u+w shop/shop.db
````

## 5. Run it again
The error is gone:
````text
[ 'Shoes', 'Hat' ]
````
