# A React component changes its state on every render

Tested on 2026-12-30 with Node.js 26.15.1, npm 11.21.3, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.5, z3-solver 5.5.0, typescript 7.1.2, jsdom 31.3.0.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
npm pkg set scripts.build='esbuild server.jsx --bundle --platform=node --packages=external --format=esm --outfile=dist/server.js'
write src/Cart.jsx <<'E'
import React, { useState } from 'react';

export function Cart() {
  const [count, setCount] = useState(0);
  return <button onClick={setCount(count + 1)}>Shoes: {count}</button>;
}
E
write server.jsx <<'E'
import express from 'express';
import React from 'react';
import { renderToString } from 'react-dom/server';
import { Cart } from './src/Cart.jsx';

const app = express();
app.get('/', (req, res) => res.send(renderToString(<Cart />)));
app.listen(process.env.PORT);
E
````

## 2. Run the app
````sh
npm run build
serve node dist/server.js
page / --fail-with-body -o page.html || { grep -m 1 -A 3 '^Error' server.log; return 1; }
cat page.html
````

It fails with the real error:
````text
> app@1.0.0 build
> esbuild server.jsx --bundle --platform=node --packages=external --format=esm --outfile=dist/server.js
  dist/server.js  521b 
⚡ Done in 4ms
curl: (22) The requested URL returned error: 500
Error: Too many re-renders. React limits the number of renders to prevent an infinite loop.
    at dispatchAction (/app/node_modules/react-dom/cjs/react-dom-server-legacy.node.development.js:4147:15)
    at Cart (file:///app/dist/server.js:10:67)
    at renderWithHooks (/app/node_modules/react-dom/cjs/react-dom-server-legacy.node.development.js:5371:22)
````

## 3. What Oopsdex says
````text
❌ A React component changes its state on every render
   Too many re-renders. React limits the number of renders to prevent an infinite loop.
````

## 4. Step 1 of the fix

> 1. Give the button a function, don't call it:
>    ```jsx
>    <button onClick={setCount(count + 1)}>        // wrong: runs on every render
>    <button onClick={() => setCount(count + 1)}>  // right: runs on a click
>    ```

````sh
sed -i 's/onClick={setCount(count + 1)}/onClick={() => setCount(count + 1)}/' src/Cart.jsx
````

Ran with Node.js 26.15.1, npm 11.21.3, express 5.3.0, react 19.3.1, react-dom 19.3.1, jsdom 31.3.0.
The error is gone:
````text
> app@1.0.0 build
> esbuild server.jsx --bundle --platform=node --packages=external --format=esm --outfile=dist/server.js
  dist/server.js  527b 
⚡ Done in 54ms
<button>Shoes: <!-- -->0</button>
````
