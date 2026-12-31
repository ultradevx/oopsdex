# Node.js doesn't trust the certificate of the server

Tested on 2026-12-30 with Node.js 22.24.0, npm 10.9.9.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# A server with a certificate that we made ourselves. The system knows it: programs on Linux
# read the certificates of the system from this file. But Node.js has its own list.
openssl req -x509 -newkey rsa:2048 -nodes -keyout key.pem -out company.pem -days 2 \
  -subj /CN=localhost -addext subjectAltName=DNS:localhost
write visit.js <<'E'
import fs from "node:fs";
import https from "node:https";

const files = { key: fs.readFileSync("key.pem"), cert: fs.readFileSync("company.pem") };
const server = https.createServer(files, (req, res) => res.end("Welcome"));
server.listen(process.env.PORT, async () => {
  const page = await fetch(`https://localhost:${process.env.PORT}`);
  console.log(await page.text());
  process.exit();
});
E
npm pkg set scripts.visit='SSL_CERT_FILE=company.pem node visit.js'
````

## 2. Run the app
````sh
npm run visit
````

It fails with the real error:
````text
> app@1.0.0 visit
> SSL_CERT_FILE=company.pem node visit.js
node:internal/deps/undici/undici:15503
      Error.captureStackTrace(err);
            ^
TypeError: fetch failed
    at node:internal/deps/undici/undici:15503:13
    at process.processTicksAndRejections (node:internal/process/task_queues:103:5)
    at async Server.<anonymous> (file:///app/visit.js:7:16) {
  [cause]: Error: self-signed certificate
      at TLSSocket.onConnectSecure (node:internal/tls/wrap:1879:34)
      at TLSSocket.emit (node:events:519:28)
      at TLSSocket._finishInit (node:internal/tls/wrap:1264:8)
      at ssl.onhandshakedone (node:internal/tls/wrap:1050:12) {
    code: 'DEPTH_ZERO_SELF_SIGNED_CERT'
  }
}
Node.js v22.24.0
````

## 3. What Oopsdex says
````text
❌ Node.js doesn't trust the certificate of the server
   Error: self-signed certificate
````

## 4. Steps 1 and 2 of the fix

> 1. In a company, ask for its root certificate as a `.pem` file. For your own test
>    server, take the certificate that you made.

> 2. Tell Node.js to trust it too, before the program starts. This also works for npm:
>    - macOS and Linux: `export NODE_EXTRA_CA_CERTS=/path/to/company.pem`
>    - PowerShell: `$env:NODE_EXTRA_CA_CERTS = "C:\certs\company.pem"`

````sh
npm pkg set scripts.visit='export NODE_EXTRA_CA_CERTS=$PWD/company.pem; node visit.js'
````

Ran with Node.js 22.24.0, npm 10.9.9.
The error is gone:
````text
> app@1.0.0 visit
> export NODE_EXTRA_CA_CERTS=$PWD/company.pem; node visit.js
Welcome
````

## 5. Step 3 of the fix

> 3. If your browser opens the address without a warning, your system knows the certificate
>    already. Node.js 22.15 or newer can use that, but not 23.0 to 23.8:
>    `node --use-system-ca app.js`

````sh
npm pkg set scripts.visit='SSL_CERT_FILE=company.pem node --use-system-ca visit.js'
````

Ran with Node.js 22.24.0, npm 10.9.9.
The error is gone:
````text
> app@1.0.0 visit
> SSL_CERT_FILE=company.pem node --use-system-ca visit.js
Welcome
````

The same with other versions:

| Node.js | Before | After |
| --- | --- | --- |
| 22.14.0 | the error | doesn't work |
| 22.15.0 | the error | works |
| 22.24.0 | the error | works |
| 23.8.0 | the error | doesn't work |
| 23.9.0 | the error | works |
| 26.15.1 | the error | works |

With Node.js 22.14.0 it fails:
````text
> app@1.0.0 visit
> SSL_CERT_FILE=company.pem node --use-system-ca visit.js
node: bad option: --use-system-ca
````

With Node.js 23.8.0 it fails:
````text
> app@1.0.0 visit
> SSL_CERT_FILE=company.pem node --use-system-ca visit.js
node:internal/deps/undici/undici:13502
      Error.captureStackTrace(err);
            ^
TypeError: fetch failed
    at node:internal/deps/undici/undici:13502:13
    at process.processTicksAndRejections (node:internal/process/task_queues:105:5)
… (2 more lines) …
      at TLSSocket.onConnectSecure (node:_tls_wrap:1679:34)
      at TLSSocket.emit (node:events:507:28)
      at TLSSocket._finishInit (node:_tls_wrap:1078:8)
      at ssl.onhandshakedone (node:_tls_wrap:864:12) {
    code: 'DEPTH_ZERO_SELF_SIGNED_CERT'
  }
}
Node.js v23.8.0
````
