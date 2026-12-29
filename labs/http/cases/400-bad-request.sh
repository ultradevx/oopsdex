entry=http/400-bad-request

cause() {
  write routes.js <<'E'
  import fs from 'node:fs';
  import express from 'express';

  export function routes(app) {
    app.post('/api/posts', express.json(), (req, res) => res.send(`Saved ${req.body.title}`));
  }
E
  echo '{"method":"POST","path":"/api/posts","headers":{"Content-Type":"application/json"},"body":"{title: Hello}"}' > request.json
}

try() {
  ask
}

fix() {
  # Turn the object into JSON before you send it.
  echo '{"method":"POST","path":"/api/posts","headers":{"Content-Type":"application/json"},"body":"{\"title\":\"Hello\"}"}' > request.json
}
