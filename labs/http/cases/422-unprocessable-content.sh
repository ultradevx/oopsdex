entry=http/422-unprocessable-content

cause() {
  write routes.js <<'E'
  import fs from 'node:fs';
  import express from 'express';

  export function routes(app) {
    app.post('/api/users', express.json(), (req, res) => {
      if (!String(req.body.email).includes('@')) {
        return res.status(422).json({ errors: { email: 'must be an email address' } });
      }
      res.send('Saved');
    });
  }
E
  echo '{"method":"POST","path":"/api/users","headers":{"Content-Type":"application/json"},"body":"{\"email\":\"ana\"}"}' > request.json
}

try() {
  ask
}

fix() {
  # The answer names the field. Send a real email address.
  echo '{"method":"POST","path":"/api/users","headers":{"Content-Type":"application/json"},"body":"{\"email\":\"ana@example.com\"}"}' > request.json
}
