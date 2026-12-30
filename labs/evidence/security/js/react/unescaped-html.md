# A React component prints HTML without escaping it (XSS)

Tested on 2026-12-30 with Node.js 26.15.1, npm 11.21.3, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.5, z3-solver 5.5.0, typescript 7.1.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
npm pkg set scripts.build='esbuild server.jsx --bundle --platform=node --packages=external --format=esm --outfile=dist/server.js'
write server.jsx <<'E'
import express from 'express';
import React from 'react';
import { renderToString } from 'react-dom/server';

function Comment({ comment }) {
  return <div dangerouslySetInnerHTML={{ __html: comment.body }} />;
}

const app = express();
app.get('/comment', (req, res) => {
  res.send(renderToString(<Comment comment={{ body: req.query.body }} />));
});
app.listen(process.env.PORT);
E
````

## 2. Attack it
````sh
npm run build
serve node dist/server.js
page '/comment?body=<script>steal()</script>' | shows '<script>steal()</script>'
````

The attack works:
````text
> app@1.0.0 build
> esbuild server.jsx --bundle --platform=node --packages=external --format=esm --outfile=dist/server.js
  dist/server.js  469b 
⚡ Done in 3ms
<div><script>steal()</script></div>
````

## 3. What Oopsdex finds
````text
server.jsx:6
  return <div dangerouslySetInnerHTML={{ __html: comment.body }} />;
````

## 4. Step 1 of the fix

> 1. Print it as text: `<div>{comment.body}</div>`. React escapes it for you.

````sh
sed -i 's|<div dangerously.*/>|<div>{comment.body}</div>|' server.jsx
````

Ran with Node.js 26.15.1, npm 11.21.3, express 5.3.0, react 19.3.1, react-dom 19.3.1.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
> app@1.0.0 build
> esbuild server.jsx --bundle --platform=node --packages=external --format=esm --outfile=dist/server.js
  dist/server.js  434b 
⚡ Done in 8ms
<div>&lt;script&gt;steal()&lt;/script&gt;</div>
````

## 5. Step 2 of the fix

> 2. If it must be HTML, clean it first, for example with DOMPurify:
>    `__html: DOMPurify.sanitize(comment.body)`
>    DOMPurify needs a browser. If React also renders on the server, use the
>    `isomorphic-dompurify` package.

````sh
# React renders on the server here, so it needs the package that also works there.
npm install isomorphic-dompurify
sed -i "1i import DOMPurify from 'isomorphic-dompurify';" server.jsx
sed -i 's/__html: comment.body/__html: DOMPurify.sanitize(comment.body)/' server.jsx
````

Ran with Node.js 26.15.1, npm 11.21.3, express 5.3.0, react 19.3.1, react-dom 19.3.1, isomorphic-dompurify 4.11.0.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
> app@1.0.0 build
> esbuild server.jsx --bundle --platform=node --packages=external --format=esm --outfile=dist/server.js
  dist/server.js  535b 
⚡ Done in 89ms
<div></div>
````
