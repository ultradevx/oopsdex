# The server could not read your request (400)

Tested on 2026-12-30 with Node.js 26.15.1, express 5.3.0, axios 1.23.0, express-rate-limit 8.7.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write app.js <<'E'
import express from 'express';

export const app = express();
app.post('/api/posts', express.json(), (req, res) => {
  if (!req.body?.title) return res.status(400).send('The title is missing');
  res.send(`Saved ${req.body.title}`);
});
E
write request.js <<'E'
const data = { title: 'Hello' };
export const request = { method: 'POST', path: '/api/posts', body: data };
E
````

## 2. Run the app
````sh
ask
````

It fails with the real error:
````text
AxiosError: Request failed with status code 400
````

## 3. What Oopsdex says
````text
❌ The server could not read your request (400)
   Request failed with status code 400
````

## 4. Steps 2 and 3 of the fix

> 2. Turn objects into JSON before you send them: `body: JSON.stringify(data)`

> 3. Add the header `"Content-Type": "application/json"` when you send JSON.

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
