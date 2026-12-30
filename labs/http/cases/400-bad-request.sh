entry=http/400-bad-request

cause() {
  write app.js <<'E'
  import express from 'express';

  export const app = express();
  app.post('/api/posts', express.json(), (req, res) => {
    if (!req.body?.title) return res.status(400).send('The title is missing');
    res.send(`Saved ${req.body.title}`);
  });
E
  write request.js <<'E'
  const data = { title: 'Hello' };
  export const request = { method: 'POST', path: '/api/posts', body: data };
E
}

try() {
  ask
}

fix_2_3() {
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
