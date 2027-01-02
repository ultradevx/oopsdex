---
title: Express didn't read the body of the request
match: 'TypeError: Cannot destructure property ''[^'']+'' of ''.*req\.body.*'' as it is undefined'
example: 'TypeError: Cannot destructure property ''name'' of ''req.body'' as it is undefined.'
links: https://expressjs.com/en/5x/api.html
---

## Cause
`req.body` is `undefined`, so no value can be taken out of it. Express only fills it when
something reads the body, and in Express 5 it stays `undefined` without that.

## Fix
1. Add the reader for JSON before your routes:
   `app.use(express.json());`
2. For a normal HTML form, add this one instead or as well:
   `app.use(express.urlencoded({ extended: true }));`
3. Check that the request says what it sends, with the header
   `Content-Type: application/json`. Without it, `express.json()` skips the body.
4. If a request may come without a body, give a default value:
   `const { name } = req.body ?? {};`
