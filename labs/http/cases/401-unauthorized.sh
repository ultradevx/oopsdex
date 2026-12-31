entry=http/401-unauthorized

cause() {
  write app.js <<'E'
  import express from 'express';

  export const app = express();
  app.get('/api/me', (req, res) => {
    if (req.get('Authorization') !== 'Bearer my-token') return res.sendStatus(401);
    res.send('You are Ana');
  });
E
  write request.js <<'E'
  const token = 'my-token';
  export const request = { path: '/api/me', headers: { Authorization: token } };
E
}

try() {
  ask
}

fix_2() {
  sed -i 's/Authorization: token/Authorization: "Bearer " + token/' request.js
}
