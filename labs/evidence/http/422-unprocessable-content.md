# The server didn't accept a value you sent (422)

Tested on 2026-12-30 with Node.js 26.15.1, express 5.3.0, axios 1.23.0, express-rate-limit 8.7.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write app.js <<'E'
import express from 'express';

export const app = express();
app.post('/api/products', express.json(), (req, res) => {
  const { name, price } = req.body;
  if (!name) return res.status(422).json({ errors: { name: 'is missing' } });
  if (typeof price !== 'number') return res.status(422).json({ errors: { price: 'must be a number' } });
  res.send(`Saved ${name} for ${price}`);
});
E
write request.js <<'E'
const data = { title: 'Shoes', price: "20" };
export const request = {
  method: 'POST',
  path: '/api/products',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify(data),
};
E
````

## 2. Run the app
````sh
ask
````

It fails with the real error:
````text
AxiosError: Request failed with status code 422
````

## 3. What Oopsdex says
````text
❌ The server didn't accept a value you sent (422)
   Request failed with status code 422
````

## 4. Steps 2 and 3 of the fix

> 2. Compare the names you send with the names the server expects, letter by letter.

> 3. Check the types. `"20"` is text and `20` is a number.

````sh
# The server calls it "name". And the price is a number there, not a text.
sed -i -e 's/title:/name:/' -e 's/"20"/20/' request.js
````

Ran with Node.js 26.15.1, express 5.3.0.
The error is gone:
````text
200 Saved Shoes for 20
````
