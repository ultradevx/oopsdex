entry=http/405-method-not-allowed

cause() {
  write routes.js <<'E'
  import fs from 'node:fs';
  import express from 'express';

  export function routes(app) {
    app.route('/api/posts')
      .get((req, res) => res.send('All posts'))
      .all((req, res) => res.set('Allow', 'GET').sendStatus(405));
  }
E
  echo '{"method":"POST","path":"/api/posts"}' > request.json
}

try() {
  ask
}

fix() {
  # Use the method that the route expects. The Allow header names it.
  echo '{"path":"/api/posts"}' > request.json
}
