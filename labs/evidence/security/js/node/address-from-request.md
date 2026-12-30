# A visitor may choose which address Node.js opens (SSRF)

Tested on 2026-12-30 with Node.js 26.15.1, npm 11.21.3, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.5, z3-solver 5.5.0, typescript 7.1.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
openssl req -x509 -newkey rsa:2048 -nodes -subj '/CN=localhost' -addext 'subjectAltName=DNS:localhost' \
  -keyout pictures.key -out pictures.pem
write server.js <<'E'
import fs from 'node:fs';
import http from 'node:http';
import https from 'node:https';
import express from 'express';

const [shop, secret, pictures] = [0, 1, 2].map((n) => Number(process.env.PORT) + n);
// Only for programs on this server.
http.createServer((req, res) => res.end('customers: 3 secret names')).listen(secret, '127.0.0.1');
// Another website, with our pictures.
const files = { key: fs.readFileSync('pictures.key'), cert: fs.readFileSync('pictures.pem') };
https.createServer(files, (req, res) => res.end(`a nice picture: ${req.url}`)).listen(pictures);

const app = express();
app.get('/', (req, res) => res.send(`<img src="/preview?url=https://localhost:${pictures}/logo">`));
app.get('/preview', async (req, res) => {
  const answer = await fetch(req.query.url);
  res.send(await answer.text());
});
app.listen(shop);
E
````

## 2. Attack it
````sh
open_shop
# The shop uses "name" only after step 1.
local secret=http://127.0.0.1:$((PORT + 1))/
page "/preview?url=$secret&name=$secret" | shows 'secret names'
````

The attack works:
````text
customers: 3 secret names
````

## 3. What Oopsdex finds
````text
server.js:16
  const answer = await fetch(req.query.url);
````

## 4. Step 1 of the fix

> 1. Write the address yourself, and take only a small part from the visitor:
>    `fetch("https://api.example.com/cities/" + encodeURIComponent(req.query.city))`

````sh
# The visitor only sends the name of the picture.
sed -i 's#?url=https://localhost:${pictures}/#?name=#' server.js
sed -i 's#fetch(.*#fetch(`https://localhost:${pictures}/` + encodeURIComponent(req.query.name));#' server.js
````

Ran with Node.js 26.15.1, express 5.3.0.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
a nice picture: /http%3A%2F%2F127.0.0.1%3A17503%2F
````

## 5. Step 2 of the fix

> 2. If visitors must choose the website, allow only the ones you know:
>    ```js
>    const address = new URL(req.query.url);
>    const allowed = ["images.example.com", "cdn.example.com"];
>    if (address.protocol !== "https:" || !allowed.includes(address.hostname)) {
>      return res.sendStatus(400);
>    }
>    const answer = await fetch(address, { redirect: "error" });
>    ```

````sh
sed -i 's#const answer = .*#const address = new URL(req.query.url);\n\
  const allowed = ["localhost"];\n\
  if (address.protocol !== "https:" || !allowed.includes(address.hostname)) {\n\
    return res.sendStatus(400);\n\
  }\n\
  const answer = await fetch(address, { redirect: "error" });#' server.js
````

Ran with Node.js 26.15.1, express 5.3.0.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
Bad Request
````
