---
title: The app doesn't check who its MongoDB server is
files:
  - '*.js'
  - '*.ts'
  - '*.mjs'
  - '*.cjs'
  - '*.py'
match: '\b(tlsAllowInvalidCertificates|tlsAllowInvalidHostnames|tlsInsecure)["'']?\s*[:=]\s*["'']?[tT]rue\b'
unsafe:
  - 'mongoose.connect(url, { tlsAllowInvalidCertificates: true });'
  - 'client = MongoClient(url, tls=True, tlsAllowInvalidCertificates=True)'
  - 'const url = "mongodb://db.example.com/shop?tls=true&tlsInsecure=true";'
safe:
  - 'mongoose.connect(url, { tlsCAFile: ''ca.pem'' });'
  - 'client = MongoClient(url, tls=True, tlsCAFile="ca.pem")'
  - 'tlsAllowInvalidCertificates: false,'
fix:
  - title: Check the certificate again
    replace: '\b((tlsAllowInvalidCertificates|tlsAllowInvalidHostnames|tlsInsecure)["'']?\s*[:=]\s*["'']?)true\b'
    with: '${1}false'
    fixed:
      - unsafe: 'mongoose.connect(url, { tlsAllowInvalidCertificates: true });'
        fixed: 'mongoose.connect(url, { tlsAllowInvalidCertificates: false });'
      - unsafe: 'const url = "mongodb://db.example.com/shop?tls=true&tlsInsecure=true";'
        fixed: 'const url = "mongodb://db.example.com/shop?tls=true&tlsInsecure=false";'
  - title: Check the certificate again in Python
    replace: '\b((tlsAllowInvalidCertificates|tlsAllowInvalidHostnames|tlsInsecure)["'']?\s*[:=]\s*)True\b'
    with: '${1}False'
    fixed:
      - unsafe: 'client = MongoClient(url, tls=True, tlsAllowInvalidCertificates=True)'
        fixed: 'client = MongoClient(url, tls=True, tlsAllowInvalidCertificates=False)'
links:
  - https://www.mongodb.com/docs/drivers/node/current/security/tls/
  - https://www.mongodb.com/docs/languages/python/pymongo-driver/current/security/tls/
---

## Risk
The connection is encrypted, but it could be with anyone. Somebody on the network can
pretend to be the database, and read or change everything, including passwords.

## Fix
1. Remove the setting. With MongoDB Atlas, it works without it.
2. If your own server uses a certificate that you made yourself, trust only that one:
   - Node.js: `mongoose.connect(url, { tls: true, tlsCAFile: 'ca.pem' })`
   - Python: `MongoClient(url, tls=True, tlsCAFile="ca.pem")`
3. If the error says that the name doesn't fit, use the name in the address that is in the
   certificate, and not the IP address.
4. If Python doesn't find the usual certificates, install `certifi` and use its file:
   `MongoClient(url, tlsCAFile=certifi.where())`
