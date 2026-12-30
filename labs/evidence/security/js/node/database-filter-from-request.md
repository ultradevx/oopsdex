# A visitor may be able to change a MongoDB filter (NoSQL injection)

Tested on 2026-12-30 with Node.js 26.15.1, npm 11.21.3, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.5, z3-solver 5.5.0, typescript 7.1.2, bcrypt 6.0.0, mingo 7.2.8.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
# Mingo understands the same filters as MongoDB, without a database server.
npm install mingo
write users.js <<'E'
import { find } from 'mingo';

const users = [{ email: 'admin@shop.example', password: 'nobody-knows-this' }];
export const User = { findOne: async (filter) => find(users, filter).next() };
E
write server.js <<'E'
import express from 'express';
import { User } from './users.js';

const app = express();
app.use(express.json());
app.post('/login', async (req, res) => {
  const user = await User.findOne({ email: req.body.email, password: req.body.password });
  res.send(user ? `Welcome ${user.email}` : 'Wrong password');
});
app.listen(process.env.PORT);
E
````

## 2. Attack it
````sh
serve node server.js
page /login -H 'Content-Type: application/json' \
  -d '{"email": "admin@shop.example", "password": {"$ne": ""}}' | shows Welcome
````

The attack works:
````text
Welcome admin@shop.example
````

## 3. What Oopsdex finds
````text
server.js:7
  const user = await User.findOne({ email: req.body.email, password: req.body.password });
````

## 4. Steps 1 and 2 of the fix

> 1. Turn the value into text: `User.findOne({ email: String(req.body.email) })`

> 2. Never compare passwords in the filter. Find the user by email, and then check the
>    password with `bcrypt.compare`.

````sh
# The database keeps a hash of the password, and not the password.
npm install bcrypt
sed -i "1i import bcrypt from 'bcrypt';" users.js server.js
sed -i "s/'nobody-knows-this'/await bcrypt.hash('nobody-knows-this', 10)/" users.js
sed -i 's/const user = .*/const user = await User.findOne({ email: String(req.body.email) });\n\
  const right = user \&\& (await bcrypt.compare(String(req.body.password), user.password));/' server.js
sed -i 's/res.send(user ?/res.send(right ?/' server.js
````

Ran with Node.js 26.15.1, npm 11.21.3, express 5.3.0, bcrypt 6.0.0, mingo 7.2.8.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
Wrong password
````

## 5. Step 1 of the fix

> 1. Turn the value into text: `User.findOne({ email: String(req.body.email) })`

````sh
sed -i 's/email: req.body.email, password: req.body.password/email: String(req.body.email), password: String(req.body.password)/' server.js
````

Ran with Node.js 26.15.1, npm 11.21.3, express 5.3.0, mingo 7.2.8.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
Wrong password
````
