# JavaScript code uses a value that isn't there

Tested on 2026-12-30 with Node.js 26.15.1, npm 11.21.3, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.5, z3-solver 5.5.0, typescript 7.1.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write server.js <<'E'
import express from 'express';

const users = [{ id: 1, name: 'Ana' }];
const app = express();
app.get('/users/:id', (req, res) => {
  const user = users.find((user) => user.id === Number(req.params.id));
  res.send(`Hello ${user.name}`);
});
app.listen(process.env.PORT);
E
````

## 2. Run the app
````sh
serve node server.js
# This user doesn't exist.
page /users/2 --fail || { cat server.log; return 1; }
````

It fails with the real error:
````text
curl: (22) The requested URL returned error: 500
TypeError: Cannot read properties of undefined (reading 'name')
    at file:///app/server.js:7:26
    at Layer.handleRequest (/app/node_modules/router/lib/layer.js:169:33)
    at next (/app/node_modules/router/lib/route.js:163:13)
    at Route.dispatch (/app/node_modules/router/lib/route.js:123:3)
    at handle (/app/node_modules/router/index.js:449:11)
    at Layer.handleRequest (/app/node_modules/router/lib/layer.js:169:33)
    at /app/node_modules/router/index.js:309:15
    at param (/app/node_modules/router/index.js:637:14)
    at param (/app/node_modules/router/index.js:647:14)
    at processParams (/app/node_modules/router/index.js:700:3)
````

## 3. What Oopsdex says
````text
❌ JavaScript code uses a value that isn't there
   Cannot read properties of undefined (reading 'name')
````

## 4. Step 3 of the fix

> 3. If it can really be missing, for example after `find()`, handle that first:
>    `if (!user) return "User not found"`

````sh
sed -i "s/^  res.send/  if (!user) return res.send('User not found');\n&/" server.js
````

Ran with Node.js 26.15.1, express 5.3.0.
The error is gone:
````text
User not found
````

## 5. Step 4 of the fix

> 4. If a missing value is fine, use `?.` and a default: `user?.name ?? "Guest"`

````sh
sed -i "s/user.name}/user?.name ?? 'Guest'}/" server.js
````

Ran with Node.js 26.15.1, express 5.3.0.
The error is gone:
````text
Hello Guest
````
