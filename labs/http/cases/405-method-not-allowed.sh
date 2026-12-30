entry=http/405-method-not-allowed

cause() {
  write app.js <<'E'
  import express from 'express';

  export const app = express();
  app.route('/api/posts')
    .get((req, res) => res.send('All posts'))
    .all((req, res) => res.set('Allow', 'GET').sendStatus(405));
E
  write request.js <<'E'
  // The page wants to show all posts.
  export const request = { method: 'POST', path: '/api/posts' };
E
}

try() {
  ask
}

fix_2() {
  sed -i "s/method: 'POST'/method: 'GET'/" request.js
}
