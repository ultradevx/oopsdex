---
title: A visitor may choose which address Node.js opens (SSRF)
files:
  - '*.js'
  - '*.jsx'
  - '*.ts'
  - '*.tsx'
  - '*.mjs'
  - '*.cjs'
match:
  - '(^|[^\w.$])(fetch|axios|got|needle|request)(\.\w+)?\(\s*(new URL\()?[`"''$\{\s]*(https?://\$\{)?\s*req\.(query|body|params)\b'
  - '\bhttps?\.(get|request)\(\s*[`"''$\{\s]*(https?://\$\{)?\s*req\.(query|body|params)\b'
from: '^(?:req|request)\.(?:query|body|params)$'
clean: '^(?:parseInt|parseFloat|Number|BigInt|Boolean|Number\.parseInt|Number\.parseFloat)$'
into:
  - '^(?:fetch|axios|got|needle|request)(?:\.\w+)?$'
  - '^https?\.(?:get|request)$'
before: '^(?:https?:)?(?://)?$'
checked:
  - '\.startsWith$'
  - '^URL(?:\.\w+)?$'
unsafe:
  - 'const answer = await fetch(req.query.url);'
  - 'const { data } = await axios.get(`http://${req.query.host}/status`);'
  - 'https.get(req.body.url, (answer) => answer.pipe(res));'
  - 'const answer = await got(req.body.url);'
  - |
    const host = req.body.host;
    const address = `https://${host}/status`;
    const answer = await fetch(address);
safe:
  - 'const answer = await fetch(`https://api.example.com/cities/${encodeURIComponent(req.query.city)}`);'
  - 'const answer = await fetch(address);'
  - 'const user = await users.fetch(req.params.id);'
  - |
    const city = req.query.city;
    const address = `https://api.example.com/cities/${city}`;
    const answer = await fetch(address);
  - |
    const url = req.query.url;
    const { protocol, hostname } = new URL(url);
    if (protocol !== "https:" || !allowed.includes(hostname)) return res.sendStatus(400);
    const answer = await fetch(url);
links: https://cheatsheetseries.owasp.org/cheatsheets/Server_Side_Request_Forgery_Prevention_Cheat_Sheet.html
---

## Risk
Your server can open addresses that a visitor can't, like `http://localhost:9200` or the
page where a cloud server keeps its keys. With this, a visitor reads them through your
app. This is called server-side request forgery (SSRF).

## Fix
1. Write the address yourself, and take only a small part from the visitor:
   `fetch("https://api.example.com/cities/" + encodeURIComponent(req.query.city))`
2. If visitors must choose the website, allow only the ones you know:
   ```js
   const address = new URL(req.query.url);
   const allowed = ["images.example.com", "cdn.example.com"];
   if (address.protocol !== "https:" || !allowed.includes(address.hostname)) {
     return res.sendStatus(400);
   }
   const answer = await fetch(address, { redirect: "error" });
   ```
3. A list of forbidden addresses isn't enough. There are too many ways to write the same
   address, and a redirect can lead to another one.
