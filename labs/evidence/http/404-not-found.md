# The server has nothing at this address (404)

Tested on 2026-12-30 with Node.js 26.15.1, express 5.3.0, axios 1.23.0, express-rate-limit 8.7.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write app.js <<'E'
import express from 'express';

export const app = express();
app.get('/api/posts', (req, res) => res.send('All posts'));
E
write request.js <<'E'
export const request = { path: '/api/post' };
E
````

## 2. Run the app
````sh
ask
````

It fails with the real error:
````text
AxiosError: Request failed with status code 404
````

## 3. What Oopsdex says
````text
❌ The server has nothing at this address (404)
   Request failed with status code 404
````

## 4. Step 2 of the fix

> 2. Compare the address with the routes of the server, letter by letter. In Laravel, this
>    shows them all: `php artisan route:list`

````sh
grep 'app.get' app.js
sed -i 's#/api/post#/api/posts#' request.js
````

Ran with Node.js 26.15.1, express 5.3.0.
The error is gone:
````text
200 All posts
````
