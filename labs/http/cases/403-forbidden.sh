entry=http/403-forbidden

cause() {
  write routes.js <<'E'
  import fs from 'node:fs';
  import express from 'express';

  export function routes(app) {
    const roles = { 'Bearer ana-token': 'user', 'Bearer boss-token': 'admin' };
    app.get('/api/admin', (req, res) => {
      const role = roles[req.get('Authorization')];
      if (!role) return res.sendStatus(401);
      if (role !== 'admin') return res.status(403).send('Only for admins');
      res.send('All orders');
    });
  }
E
  echo '{"path":"/api/admin","headers":{"Authorization":"Bearer ana-token"}}' > request.json
}

try() {
  ask
}

fix() {
  # Use an account that has the right role.
  echo '{"path":"/api/admin","headers":{"Authorization":"Bearer boss-token"}}' > request.json
}
