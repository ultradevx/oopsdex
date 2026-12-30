# The server doesn't know who is asking (401)

Tested on 2026-12-30 with Node.js 26.15.1, express 5.3.0, axios 1.23.0, express-rate-limit 8.7.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write app.js <<'E'
import express from 'express';

export const app = express();
app.get('/api/me', (req, res) => {
  if (req.get('Authorization') !== 'Bearer my-token') return res.sendStatus(401);
  res.send('You are Ana');
});
E
write request.js <<'E'
const token = 'my-token';
export const request = { path: '/api/me', headers: { Authorization: token } };
E
````

## 2. Run the app
````sh
ask
````

It fails with the real error:
````text
AxiosError: Request failed with status code 401
````

## 3. What Oopsdex says
````text
❌ The server doesn't know who is asking (401)
   Request failed with status code 401
````

## 4. Step 2 of the fix

> 2. If the API wants a token, send it with `Bearer` and a space in front:
>    `headers: { Authorization: "Bearer " + token }`

````sh
sed -i 's/Authorization: token/Authorization: "Bearer " + token/' request.js
````

Ran with Node.js 26.15.1, express 5.3.0.
The error is gone:
````text
200 You are Ana
````
