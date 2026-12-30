# The address exists, but not for this method (405)

Tested on 2026-12-30 with Node.js 26.15.1, express 5.3.0, axios 1.23.0, express-rate-limit 8.7.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write app.js <<'E'
import express from 'express';

export const app = express();
app.route('/api/posts')
  .get((req, res) => res.send('All posts'))
  .all((req, res) => res.set('Allow', 'GET').sendStatus(405));
E
write request.js <<'E'
// The page wants to show all posts.
export const request = { method: 'POST', path: '/api/posts' };
E
````

## 2. Run the app
````sh
ask
````

It fails with the real error:
````text
AxiosError: Request failed with status code 405
````

## 3. What Oopsdex says
````text
❌ The address exists, but not for this method (405)
   Request failed with status code 405
````

## 4. Step 2 of the fix

> 2. Use the method that the route expects, or add a route for your method on the server.

````sh
sed -i "s/method: 'POST'/method: 'GET'/" request.js
````

Ran with Node.js 26.15.1, express 5.3.0.
The error is gone:
````text
200 All posts
````
