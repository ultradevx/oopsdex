entry=http/404-not-found

cause() {
  write routes.js <<'E'
  import fs from 'node:fs';
  import express from 'express';

  export function routes(app) {
    app.get('/api/posts', (req, res) => res.send('All posts'));
  }
E
  echo '{"path":"/api/post"}' > request.json
}

try() {
  ask
}

fix() {
  # Compare the address with the routes, letter by letter.
  echo '{"path":"/api/posts"}' > request.json
}
