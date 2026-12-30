entry=http/415-unsupported-media-type

cause() {
  write app.js <<'E'
  import express from 'express';

  export const app = express();
  app.post('/api/posts', express.json(), (req, res) => {
    if (!req.is('application/json')) return res.sendStatus(415);
    res.send(`Saved ${req.body.title}`);
  });
E
  write request.js <<'E'
  const data = { title: 'Hello' };
  export const request = { method: 'POST', path: '/api/posts', body: JSON.stringify(data) };
E
}

try() {
  ask
}

fix_2() {
  write request.js <<'E'
  const data = { title: 'Hello' };
  export const request = {
    method: 'POST',
    path: '/api/posts',
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(data),
  };
E
}
