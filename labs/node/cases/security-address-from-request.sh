entry=security/js/node/address-from-request

unsafe() {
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
}

works() {
  open_shop
  page "$(page / | grep -o '/preview[^"]*')" | shows 'a nice picture: /logo'
}

attack() {
  open_shop
  # The shop uses "name" only after step 1.
  local secret=http://127.0.0.1:$((PORT + 1))/
  page "/preview?url=$secret&name=$secret" | shows 'secret names'
}

safe_1() {
  # The visitor only sends the name of the picture.
  sed -i 's#?url=https://localhost:${pictures}/#?name=#' server.js
  sed -i 's#fetch(.*#fetch(`https://localhost:${pictures}/` + encodeURIComponent(req.query.name));#' server.js
}

safe_2() {
  sed -i 's#const answer = .*#const address = new URL(req.query.url);\n\
    const allowed = ["localhost"];\n\
    if (address.protocol !== "https:" || !allowed.includes(address.hostname)) {\n\
      return res.sendStatus(400);\n\
    }\n\
    const answer = await fetch(address, { redirect: "error" });#' server.js
}

open_shop() { NODE_EXTRA_CA_CERTS=pictures.pem serve node server.js; }
