entry=js/node/self-signed-certificate

cause() {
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
}

try() {
  npm run visit
}

works() {
  npm run visit | shows Welcome
}

fix_1_2() {
  npm pkg set scripts.visit='export NODE_EXTRA_CA_CERTS=$PWD/company.pem; node visit.js'
}

# On Linux, version 23 can do it since 23.9.
row_3="Node.js 22.14.0 22.15.0 23.8.0 23.9.0 newest"
fix_3() {
  npm pkg set scripts.visit='SSL_CERT_FILE=company.pem node --use-system-ca visit.js'
}
