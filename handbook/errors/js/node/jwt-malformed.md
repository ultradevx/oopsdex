---
title: The login token (JWT) is missing or isn't a real token
match: 'JsonWebTokenError: (jwt malformed|jwt must be provided|invalid token)'
example:
  - 'JsonWebTokenError: jwt malformed'
  - 'JsonWebTokenError: jwt must be provided'
  - 'JsonWebTokenError: invalid token'
links:
  - https://github.com/auth0/node-jsonwebtoken#errors--codes
  - https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Authorization
---

## Cause
`jwt.verify()` got something that isn't a token. A real one has three parts with dots
between them, and starts with `eyJ`. "jwt must be provided" means that nothing came.

## Fix
1. See what arrives, but only on your own computer: `console.log(typeof token, token)`
2. If it starts with `Bearer `, take only the part after the space:
   ```js
   const [scheme, token] = (req.headers.authorization ?? "").split(" ");
   if (scheme !== "Bearer" || !token) return res.status(401).end();
   ```
3. If it's the text `undefined` or `null`, the browser sent it before the login, or it
   looked under a wrong name in `localStorage`. Only send the header if there is a token.
4. If there are quotes around it, it was saved with `JSON.stringify()`. Save the text
   itself, or read it with `JSON.parse()`.
5. If nothing arrives from a cookie, check that the server uses `cookie-parser` and that
   the browser sends cookies.
6. Put `jwt.verify()` in `try` and `catch`, and answer with 401. A visitor with a bad
   token shouldn't cause an error 500.

Don't use `jwt.decode()` instead. It doesn't check the signature, so everybody could write
their own token and log in as somebody else.
