# Node.js reads a login token without checking its signature

Tested on 2026-12-30 with Node.js 26.15.1, npm 11.21.3, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.5, z3-solver 5.5.0, typescript 7.1.2, jsonwebtoken 9.0.3.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
npm install jsonwebtoken
write server.js <<'E'
import express from 'express';
import jwt from 'jsonwebtoken';

const app = express();
const key = process.env.JWT_SECRET;
app.get('/login', (req, res) => res.send(jwt.sign({ name: 'Sara', role: 'visitor' }, key)));
app.get('/me', (req, res) => {
  const user = jwt.decode(req.query.token);
  res.send(`${user.name} is ${user.role}`);
});
app.listen(process.env.PORT);
E
````

## 2. Attack it
````sh
export JWT_SECRET; JWT_SECRET=$(openssl rand -hex 32)
serve node server.js
# A token that we write ourselves, without knowing the secret.
local token
token=$(node -p 'const t = (x) => Buffer.from(JSON.stringify(x)).toString("base64url");
  `${t({ alg: "HS256", typ: "JWT" })}.${t({ name: "Eve", role: "administrator" })}.wrong`')
page "/me?token=$token" | shows 'Eve is administrator'
````

The attack works:
````text
Eve is administrator
````

## 3. What Oopsdex finds
````text
server.js:8
  const user = jwt.decode(req.query.token);
````

## 4. Steps 1 and 2 of the fix

> 1. Use `verify` with your secret, and say which algorithm is allowed:
>    `jwt.verify(token, process.env.JWT_SECRET, { algorithms: ["HS256"] })`

> 2. `verify` throws an error for a wrong or old token. Catch it and answer with 401.

````sh
sed -i "s/const user = .*/let user;\n\
  try {\n\
    user = jwt.verify(req.query.token, key, { algorithms: ['HS256'] });\n\
  } catch {\n\
    return res.sendStatus(401);\n\
  }/" server.js
````

Ran with Node.js 26.15.1, npm 11.21.3, express 5.3.0, jsonwebtoken 9.0.3.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
Unauthorized
````
