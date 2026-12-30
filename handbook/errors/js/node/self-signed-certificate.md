---
title: Node.js doesn't trust the certificate of the server
match:
  - '(Error|reason): self[- ]signed certificate'
  - 'SELF_SIGNED_CERT_IN_CHAIN'
  - 'DEPTH_ZERO_SELF_SIGNED_CERT'
example:
  - 'Error: self signed certificate in certificate chain'
  - 'npm error request to https://registry.npmjs.org/vue failed, reason: self-signed certificate'
  - 'npm error code SELF_SIGNED_CERT_IN_CHAIN'
  - 'code: ''DEPTH_ZERO_SELF_SIGNED_CERT'''
links:
  - https://nodejs.org/api/cli.html#node_extra_ca_certsfile
  - https://docs.npmjs.com/cli/using-npm/config/
---

## Cause
A certificate proves who a server is. This one was made by somebody that Node.js doesn't
know. Often a company network or a virus scanner reads the traffic and puts its own
certificate in between. Or it's a test server with a certificate that you made yourself.

## Fix
1. In a company, ask for its root certificate as a `.pem` file. For your own test
   server, take the certificate that you made.
2. Tell Node.js to trust it too, before the program starts. This also works for npm:
   - macOS and Linux: `export NODE_EXTRA_CA_CERTS=/path/to/company.pem`
   - PowerShell: `$env:NODE_EXTRA_CA_CERTS = "C:\certs\company.pem"`
3. If your browser opens the address without a warning, your system knows the certificate
   already. Node.js 22.15 or newer can use that, but not 23.0 to 23.8:
   `node --use-system-ca app.js`
4. Only for npm, this is enough: `npm config set cafile /path/to/company.pem`

Don't use `NODE_TLS_REJECT_UNAUTHORIZED=0`, `rejectUnauthorized: false` or
`npm config set strict-ssl false`. They switch the check off. Then anybody in between
can read your passwords, or give you changed packages.
