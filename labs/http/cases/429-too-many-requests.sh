entry=http/429-too-many-requests

cause() {
  write routes.js <<'E'
  import fs from 'node:fs';
  import { rateLimit } from 'express-rate-limit';

  export function routes(app) {
    // Three requests in ten seconds, to see it quickly.
    app.use(rateLimit({ windowMs: 10_000, limit: 3, legacyHeaders: false }));
    app.get('/api/search', (req, res) => res.send('Results'));
  }
E
  write search.js <<'E'
  import axios from 'axios';

  // The page searches while somebody types "shoes": once for each key.
  const search = (text) => axios.get(`http://127.0.0.1:${process.env.PORT}/api/search?q=${text}`, { proxy: false });
  let timer;
  const typed = ['s', 'sh', 'sho', 'shoe', 'shoes'].map((text) => new Promise((resolve, reject) => {
    if (process.env.WAIT) clearTimeout(timer);
    timer = setTimeout(() => search(text).then(resolve, reject), Number(process.env.WAIT ?? 0));
    if (process.env.WAIT && text !== 'shoes') resolve();
  }));
  try {
    await Promise.all(typed);
    console.log('200 Results');
  } catch (error) {
    console.log(`${error}`);
    process.exitCode = 1;
  }
E
  : > .env
}

try() {
  source .env
  APP_PORT=$PORT serve node server.js
  node search.js
}

fix() {
  # Wait until the typing stops, and search only then.
  echo "export WAIT=300" > .env
}
