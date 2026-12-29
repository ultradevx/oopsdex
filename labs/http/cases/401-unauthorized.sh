entry=http/401-unauthorized

cause() {
  write routes.js <<'E'
  import fs from 'node:fs';
  import express from 'express';

  export function routes(app) {
    app.get('/api/me', (req, res) => {
      if (req.get('Authorization') !== 'Bearer my-token') return res.sendStatus(401);
      res.send('You are Ana');
    });
  }
E
  echo '{"path":"/api/me","headers":{"Authorization":"my-token"}}' > request.json
}

try() {
  ask
}

fix() {
  # "Bearer" and a space belong in front of the token.
  echo '{"path":"/api/me","headers":{"Authorization":"Bearer my-token"}}' > request.json
}
