entry=security/js/node/database-filter-from-request

unsafe() {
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
}

login() { page /login -H 'Content-Type: application/json' -d "$1"; }

works() {
  serve node server.js
  login '{"email": "admin@shop.example", "password": "nobody-knows-this"}' | shows Welcome
  login '{"email": "admin@shop.example", "password": "a guess"}' | shows 'Wrong password'
}

attack() {
  serve node server.js
  page /login -H 'Content-Type: application/json' \
    -d '{"email": "admin@shop.example", "password": {"$ne": ""}}' | shows Welcome
}

safe_1_2() {
  # The database keeps a hash of the password, and not the password.
  npm install bcrypt
  sed -i "1i import bcrypt from 'bcrypt';" users.js server.js
  sed -i "s/'nobody-knows-this'/await bcrypt.hash('nobody-knows-this', 10)/" users.js
  sed -i 's/const user = .*/const user = await User.findOne({ email: String(req.body.email) });\n\
    const right = user \&\& (await bcrypt.compare(String(req.body.password), user.password));/' server.js
  sed -i 's/res.send(user ?/res.send(right ?/' server.js
}

safe_1() {
  sed -i 's/email: req.body.email, password: req.body.password/email: String(req.body.email), password: String(req.body.password)/' server.js
}
