entry=http/502-bad-gateway

cause() {
  write app.js <<'E'
  import express from 'express';

  export const app = express();
  app.get('/api/posts', (req, res) => res.send('All posts'));
E
  write request.js <<'E'
  export const request = { path: '/api/posts' };
E
  # nginx looks for the app on a port where nothing listens.
  start_nginx $((PORT + 2))
}

try() {
  ask_through_nginx
}

fix_3() {
  # The app listens on the next port.
  sed -i "s#proxy_pass .*#proxy_pass http://127.0.0.1:$((PORT + 1));#" nginx.conf
  nginx -s reload
  sleep 1
}
