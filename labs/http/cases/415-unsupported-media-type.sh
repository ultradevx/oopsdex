entry=http/415-unsupported-media-type

cause() {
  write routes.js <<'E'
  import fs from 'node:fs';
  import express from 'express';

  export function routes(app) {
    app.post('/api/posts', (req, res) => {
      if (!req.is('application/json')) return res.sendStatus(415);
      res.send('Saved');
    });
  }
E
  echo '{"method":"POST","path":"/api/posts","headers":{"Content-Type":"text/plain"},"body":"{\"title\":\"Hello\"}"}' > request.json
}

try() {
  ask
}

fix() {
  # Say that it is JSON.
  echo '{"method":"POST","path":"/api/posts","headers":{"Content-Type":"application/json"},"body":"{\"title\":\"Hello\"}"}' > request.json
}
