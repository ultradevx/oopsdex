# The server crashed while answering (500)

Tested on 2026-12-30 with Node.js 26.15.1, express 5.3.0, axios 1.23.0, express-rate-limit 8.7.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write app.js <<'E'
import express from 'express';

export const app = express();
app.get('/api/hello', (req, res) => {
  res.send(`Hello ${req.query.name.toUpperCase()}`);
});
E
write request.js <<'E'
export const request = { path: '/api/hello' };
E
````

## 2. Run the app
````sh
ask
# Somebody else still forgets the name.
page /api/hello --include | shows '400 Bad Request'
````

It fails with the real error:
````text
AxiosError: Request failed with status code 500
````

## 3. What Oopsdex says
````text
❌ The server crashed while answering (500)
   Request failed with status code 500
````

## 4. Steps 3 and 4 of the fix

> 3. Check what you send. If the server didn't expect an empty or missing value, it can
>    crash on it.

> 4. In your server code, check the input first and answer 400 when it is wrong.

````sh
sed -i 's#/api/hello#/api/hello?name=Ana#' request.js
sed -i "s/^  res.send/  if (!req.query.name) return res.status(400).send('The name is missing');\n&/" app.js
````

Ran with Node.js 26.15.1, express 5.3.0.
The error is gone:
````text
200 Hello ANA
HTTP/1.1 400 Bad Request
X-Powered-By: Express
Content-Type: text/html; charset=utf-8
Content-Length: 19
ETag: W/"13-froGbqIB2EYNZWDYzSkN+Fnp8ww"
Date: Wed, 30 Dec 2026 18:41:20 GMT
Connection: keep-alive
Keep-Alive: timeout=5
The name is missing
````
