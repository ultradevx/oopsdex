entry=http/503-service-unavailable

cause() {
  write routes.js <<'E'
  import fs from 'node:fs';
  import express from 'express';

  export function routes(app) {
    app.use((req, res, next) => {
      if (fs.existsSync('maintenance')) return res.set('Retry-After', '60').sendStatus(503);
      next();
    });
    app.get('/api/posts', (req, res) => res.send('All posts'));
  }
E
  touch maintenance
  echo '{"path":"/api/posts"}' > request.json
}

try() {
  ask
}

fix() {
  # End the maintenance.
  rm maintenance
}
