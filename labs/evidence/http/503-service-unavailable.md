# The server cannot answer right now (503)

Tested on 2026-12-30 with Node.js 26.15.1, express 5.3.0, axios 1.23.0, express-rate-limit 8.7.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write app.js <<'E'
import fs from 'node:fs';
import express from 'express';

export const app = express();
const end = Number(fs.readFileSync('maintenance-end'));
app.use((req, res, next) => {
  const seconds = Math.ceil(end - Date.now() / 1000);
  if (seconds > 0) return res.set('Retry-After', String(seconds)).sendStatus(503);
  next();
});
app.get('/api/posts', (req, res) => res.send('All posts'));
E
write request.js <<'E'
export const request = { path: '/api/posts' };
E
# Somebody works on the server for a short time.
echo $(($(date +%s) + 15)) >maintenance-end
````

## 2. Run the app
````sh
ask
````

It fails with the real error:
````text
AxiosError: Request failed with status code 503
````

## 3. What Oopsdex says
````text
❌ The server cannot answer right now (503)
   Request failed with status code 503
````

## 4. Step 1 of the fix

> 1. Wait a little and try again. The `Retry-After` header of the answer can say how long.

````sh
serve node server.js
seconds=$(page /api/posts --head | sed -n 's/^Retry-After: \([0-9]*\).*/\1/p')
sleep "$seconds"
````

Ran with Node.js 26.15.1, express 5.3.0.
The error is gone:
````text
200 All posts
````
