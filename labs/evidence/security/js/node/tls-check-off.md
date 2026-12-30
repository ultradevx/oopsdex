# Node.js doesn't check who it is talking to

Tested on 2026-12-30 with Node.js 26.15.1, npm 11.21.3, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.5, z3-solver 5.5.0, typescript 7.1.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
make_certificates
# The bank, or an impostor with a wrong certificate. Its page on $PORT shows what
# it received.
write bank.js <<'E'
import fs from 'node:fs';
import http from 'node:http';
import https from 'node:https';

const name = process.argv[2];
const port = Number(process.env.PORT);
let received = 'nothing';
const files = { key: fs.readFileSync(`${name}.key`), cert: fs.readFileSync(`${name}.pem`) };
https.createServer(files, (req, res) => {
  received = req.headers.authorization;
  res.end(`Hello from the ${name}\n`);
}).listen(port + 1, () => {
  http.createServer((req, res) => res.end(`The ${name} received: ${received}\n`)).listen(port);
});
E
write pay.js <<'E'
import fs from 'node:fs';
import https from 'node:https';

const agent = new https.Agent({ rejectUnauthorized: false });
const headers = { authorization: 'our-password' };
const url = `https://localhost:${Number(process.env.PORT) + 1}/`;
https.get(url, { agent, headers }, (res) => res.pipe(process.stdout));
E
````

## 2. Attack it
````sh
serve node bank.js impostor
node pay.js || true
page / | shows our-password
````

The attack works:
````text
Hello from the impostor
The impostor received: our-password
````

## 3. What Oopsdex finds
````text
pay.js:4
  const agent = new https.Agent({ rejectUnauthorized: false });
````

## 4. Step 2 of the fix

> 2. If the other server uses your company's own certificate, trust only that one:
>    `new https.Agent({ ca: fs.readFileSync("company-ca.pem") })`

````sh
sed -i "s/rejectUnauthorized: false/ca: fs.readFileSync('company-ca.pem')/" pay.js
````

Ran with Node.js 26.15.1.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
node:events:505
    throw er; // Unhandled 'error' event
    ^
Error: self-signed certificate; if the root CA is installed locally, try running Node.js with --use-system-ca
    at TLSSocket.onConnectSecure (node:internal/tls/wrap:1886:34)
    at TLSSocket.emit (node:events:514:20)
… (7 more lines) …
    at emitErrorCloseNT (node:internal/streams/destroy:129:3)
    at process.processTicksAndRejections (node:internal/process/task_queues:90:21) {
  code: 'DEPTH_ZERO_SELF_SIGNED_CERT'
}
Node.js v26.15.1
The impostor received: nothing
````
