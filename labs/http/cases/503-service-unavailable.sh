entry=http/503-service-unavailable

cause() {
  write app.js <<'E'
  import fs from 'node:fs';
  import express from 'express';

  export const app = express();
  const end = Number(fs.readFileSync('maintenance-end'));
  app.use((req, res, next) => {
    const seconds = Math.ceil(end - Date.now() / 1000);
    if (seconds > 0) return res.set('Retry-After', String(seconds)).sendStatus(503);
    next();
  });
  app.get('/api/posts', (req, res) => res.send('All posts'));
E
  write request.js <<'E'
  export const request = { path: '/api/posts' };
E
  # Somebody works on the server for a short time.
  echo $(($(date +%s) + 15)) >maintenance-end
}

try() {
  ask
}

fix_1() {
  serve node server.js
  seconds=$(page /api/posts --head | sed -n 's/^Retry-After: \([0-9]*\).*/\1/p')
  sleep "$seconds"
}
