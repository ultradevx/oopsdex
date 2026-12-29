entry=http/500-internal-server-error

cause() {
  write routes.js <<'E'
  import fs from 'node:fs';
  import express from 'express';

  export function routes(app) {
    app.get('/api/hello', (req, res) => res.send(`Hello ${req.query.name.toUpperCase()}`));
  }
E
  echo '{"path":"/api/hello"}' > request.json
}

try() {
  ask
}

fix() {
  # The server's log names the line that failed. A missing value must not crash it.
  sed -i 's/req.query.name.toUpperCase()/String(req.query.name ?? "guest").toUpperCase()/' routes.js
}
