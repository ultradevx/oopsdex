# The server doesn't read this kind of data (415)

Tested on 2026-12-30 with Node.js 26.15.1, express 5.3.0, axios 1.23.0, express-rate-limit 8.7.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write app.js <<'E'
import express from 'express';

export const app = express();
app.post('/api/posts', express.json(), (req, res) => {
  if (!req.is('application/json')) return res.sendStatus(415);
  res.send(`Saved ${req.body.title}`);
});
E
write request.js <<'E'
const data = { title: 'Hello' };
export const request = { method: 'POST', path: '/api/posts', body: JSON.stringify(data) };
E
````

## 2. Run the app
````sh
ask
````

It fails with the real error:
````text
AxiosError: Request failed with status code 415
````

## 3. What Oopsdex says
````text
❌ The server doesn't read this kind of data (415)
   Request failed with status code 415
````

## 4. Step 2 of the fix

> 2. To send JSON, say so:
>    `headers: { "Content-Type": "application/json" }`
>    and `body: JSON.stringify(data)`

````sh
write request.js <<'E'
const data = { title: 'Hello' };
export const request = {
  method: 'POST',
  path: '/api/posts',
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify(data),
};
E
````

Ran with Node.js 26.15.1, express 5.3.0.
The error is gone:
````text
200 Saved Hello
````
