entry=js/react/too-many-re-renders

cause() {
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
}

try() {
  npm run build
  serve node dist/server.js
  page / --fail-with-body -o page.html || { grep -m 1 -A 3 '^Error' server.log; return 1; }
  cat page.html
}

fix_1() {
  sed -i 's/onClick={setCount(count + 1)}/onClick={() => setCount(count + 1)}/' src/Cart.jsx
}

works() {
  npm install --save-dev jsdom
  write click.jsx <<'E'
  import { JSDOM } from 'jsdom';
  import React, { act } from 'react';
  import { Cart } from './src/Cart.jsx';

  // A browser (jsdom) shows the button, and somebody clicks on it.
  const { window } = new JSDOM('<div id="root"></div>');
  Object.assign(globalThis, { window, document: window.document, IS_REACT_ACT_ENVIRONMENT: true });
  const { createRoot } = await import('react-dom/client');
  const root = document.getElementById('root');
  await act(() => createRoot(root).render(<Cart />));
  await act(() => root.firstChild.click());
  console.log(root.textContent);
E
  npx esbuild click.jsx --bundle --platform=node --packages=external --format=esm --outfile=dist/click.js
  node dist/click.js | shows 'Shoes: 1'
}
