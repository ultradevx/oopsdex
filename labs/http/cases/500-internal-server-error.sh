entry=http/500-internal-server-error

cause() {
  write app.js <<'E'
  import express from 'express';

  export const app = express();
  app.get('/api/hello', (req, res) => {
    res.send(`Hello ${req.query.name.toUpperCase()}`);
  });
E
  write request.js <<'E'
  export const request = { path: '/api/hello' };
E
}

try() {
  ask
  # Somebody else still forgets the name.
  page /api/hello --include | shows '400 Bad Request'
}

fix_3_4() {
  sed -i 's#/api/hello#/api/hello?name=Ana#' request.js
  sed -i "s/^  res.send/  if (!req.query.name) return res.status(400).send('The name is missing');\n&/" app.js
}
