entry=http/404-not-found

cause() {
  write app.js <<'E'
  import express from 'express';

  export const app = express();
  app.get('/api/posts', (req, res) => res.send('All posts'));
E
  write request.js <<'E'
  export const request = { path: '/api/post' };
E
}

try() {
  ask
}

fix_2() {
  grep 'app.get' app.js
  sed -i 's#/api/post#/api/posts#' request.js
}
