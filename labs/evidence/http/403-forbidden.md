# The server knows you but doesn't allow this (403)

Tested on 2026-12-30 with Node.js 26.15.1, express 5.3.0, axios 1.23.0, express-rate-limit 8.7.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write app.js <<'E'
import express from 'express';

export const app = express();
const roles = { 'Bearer ana-token': 'support', 'Bearer boss-token': 'admin' };
const allowed = ['admin'];
app.get('/api/orders', (req, res) => {
  const role = roles[req.get('Authorization')];
  if (!role) return res.sendStatus(401);
  if (!allowed.includes(role)) return res.status(403).send('Only for admins');
  res.send('All orders');
});
E
write request.js <<'E'
export const request = { path: '/api/orders', headers: { Authorization: 'Bearer ana-token' } };
E
````

## 2. Run the app
````sh
ask
````

It fails with the real error:
````text
AxiosError: Request failed with status code 403
````

## 3. What Oopsdex says
````text
❌ The server knows you but doesn't allow this (403)
   Request failed with status code 403
````

## 4. Step 2 of the fix

> 2. Check which account you're logged in with, and whether it has the right role.

````sh
# Ana has the role "support". Log in with an account that has the right role.
sed -i 's/ana-token/boss-token/' request.js
````

Ran with Node.js 26.15.1, express 5.3.0.
The error is gone:
````text
200 All orders
````

## 5. Step 3 of the fix

> 3. Check the server's rule for this address. It may be stricter than you meant.

````sh
# The rule is too strict: the people of the support need the orders too.
sed -i "s/allowed = \['admin'\]/allowed = ['admin', 'support']/" app.js
````

Ran with Node.js 26.15.1, express 5.3.0.
The error is gone:
````text
200 All orders
````
