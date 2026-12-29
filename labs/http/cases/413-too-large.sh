entry=http/413-too-large

cause() {
  write routes.js <<'E'
  import fs from 'node:fs';
  import express from 'express';

  export function routes(app) {
    app.post('/api/photos', express.raw({ limit: '5mb' }), (req, res) => res.send(`Got ${req.body.length} bytes`));
  }
E
  use_nginx "$((PORT + 1))" ""
  echo '{"method":"POST","path":"/api/photos","headers":{"Content-Type":"application/octet-stream"},"bytes":2000000}' > request.json
}

try() {
  ask_through_nginx
}

fix() {
  # nginx allows 1 MB. Give it a higher limit inside server { }.
  use_nginx "$((PORT + 1))" "client_max_body_size 20m;"
}
