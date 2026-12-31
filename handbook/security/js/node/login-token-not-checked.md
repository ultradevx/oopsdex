---
title: Node.js reads a login token without checking its signature
files:
  - '*.js'
  - '*.jsx'
  - '*.ts'
  - '*.tsx'
  - '*.mjs'
  - '*.cjs'
match:
  - '\b(jwt|JWT|jsonwebtoken)\.decode\('
  - '\b(jwtDecode|jwt_decode|decodeJwt)\(.*\breq\.'
  - 'algorithms:\s*\[[^\]]*["'']none["'']'
except:
  - 'complete:\s*true\b[^{}]*\}\s*\)[?!]?\.header\b'
  - '(\w|\{\s*header\b[^,]*\})\s*=\s*(jwt|JWT|jsonwebtoken)\.decode\(.*complete:\s*true\b[^{}]*\}\s*\)(\s*as\s[^;]*)?\s*;?\s*$'
unsafe:
  - 'const user = jwt.decode(req.headers.authorization);'
  - 'const user = jwt.decode(req.header("Authorization"));'
  - 'const user = jwtDecode(req.cookies.token);'
  - 'const user = jwt.verify(token, key, { algorithms: ["none"] });'
  - 'const user = jwt.decode(req.cookies.token, { complete: true }).payload;'
  - 'const { payload } = jwt.decode(req.header("Authorization"), { complete: true });'
  - 'const { header, payload } = jwt.decode(req.cookies.token, { complete: true });'
safe:
  - 'const kid = jwt.decode(token, { complete: true }).header.kid;'
  - 'const user = jwt.verify(token, process.env.JWT_SECRET, { algorithms: ["HS256"] });'
  - 'const { header } = jwt.decode(token, { complete: true });'
  - 'const decoded = jwt.decode(token, { complete: true });'
  - 'const decoded = jwt.decode(token, { complete: true, json: true }) as jwt.Jwt | null;'
  - 'const user = jwtDecode(token);'
links: https://github.com/auth0/node-jsonwebtoken#readme
---

## Risk
`decode` only reads the token. It doesn't check who wrote it. So a visitor can write their
own token that says "I am the administrator", and your app believes it.

## Fix
1. Use `verify` with your secret, and say which algorithm is allowed:
   `jwt.verify(token, process.env.JWT_SECRET, { algorithms: ["HS256"] })`
2. `verify` throws an error for a wrong or old token. Catch it and answer with 401.
3. `jwtDecode` is made for the browser, to show a name for example. Never use it on the
   server to decide what somebody may do.
