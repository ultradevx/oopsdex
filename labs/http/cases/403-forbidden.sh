entry=http/403-forbidden

cause() {
  write app.js <<'E'
  import express from 'express';

  export const app = express();
  const roles = { 'Bearer ana-token': 'support', 'Bearer boss-token': 'admin' };
  const allowed = ['admin'];
  app.get('/api/orders', (req, res) => {
    const role = roles[req.get('Authorization')];
    if (!role) return res.sendStatus(401);
    if (!allowed.includes(role)) return res.status(403).send('Only for admins');
    res.send('All orders');
  });
E
  write request.js <<'E'
  export const request = { path: '/api/orders', headers: { Authorization: 'Bearer ana-token' } };
E
}

try() {
  ask
}

fix_2() {
  # Ana has the role "support". Log in with an account that has the right role.
  sed -i 's/ana-token/boss-token/' request.js
}

fix_3() {
  # The rule is too strict: the people of the support need the orders too.
  sed -i "s/allowed = \['admin'\]/allowed = ['admin', 'support']/" app.js
}
