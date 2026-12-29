entry=http/502-bad-gateway

cause() {
  write routes.js <<'E'
  import fs from 'node:fs';
  import express from 'express';

  export function routes(app) {
    app.get('/api/posts', (req, res) => res.send('All posts'));
  }
E
  # nginx looks for the app on a port where nothing listens.
  use_nginx "$((PORT + 2))" ""
  echo '{"path":"/api/posts"}' > request.json
}

try() {
  ask_through_nginx
}

fix() {
  # Compare the port after proxy_pass with the port of the app.
  use_nginx "$((PORT + 1))" ""
}
