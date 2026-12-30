entry=http/422-unprocessable-content

cause() {
  write app.js <<'E'
  import express from 'express';

  export const app = express();
  app.post('/api/products', express.json(), (req, res) => {
    const { name, price } = req.body;
    if (!name) return res.status(422).json({ errors: { name: 'is missing' } });
    if (typeof price !== 'number') return res.status(422).json({ errors: { price: 'must be a number' } });
    res.send(`Saved ${name} for ${price}`);
  });
E
  write request.js <<'E'
  const data = { title: 'Shoes', price: "20" };
  export const request = {
    method: 'POST',
    path: '/api/products',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(data),
  };
E
}

try() {
  ask
}

fix_2_3() {
  # The server calls it "name". And the price is a number there, not a text.
  sed -i -e 's/title:/name:/' -e 's/"20"/20/' request.js
}
