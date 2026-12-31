entry=http/413-too-large

cause() {
  write app.js <<'E'
  import express from 'express';

  export const app = express();
  app.use(express.json());
  app.use(express.raw({ type: 'multipart/form-data', limit: '5mb' }));
  app.post('/api/photos', async (req, res) => {
    const type = req.get('Content-Type');
    const photo = type === 'application/json'
      ? new Blob([Buffer.from(req.body.photo, 'base64')])
      : (await new Response(req.body, { headers: { 'Content-Type': type } }).formData()).get('photo');
    res.send(`Got a photo of ${photo.size} bytes`);
  });
E
  write request.js <<'E'
  // A photo of 900 KB, as text inside JSON.
  const photo = Buffer.alloc(900_000);
  export const request = {
    method: 'POST',
    path: '/api/photos',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ photo: photo.toString('base64') }),
  };
E
  start_nginx $((PORT + 1))
}

try() {
  ask_through_nginx
}

fix_1_2() {
  # With only one of the two, the other limit still answers 413.
  sed -i 's/server {/&\n      client_max_body_size 20m;/' nginx.conf
  nginx -s reload
  sleep 1
  sed -i 's/express.json()/express.json({ limit: "5mb" })/' app.js
}

fix_4() {
  write request.js <<'E'
  const photo = Buffer.alloc(900_000);
  const body = new FormData();
  body.append('photo', new Blob([photo]));
  export const request = { method: 'POST', path: '/api/photos', body };
E
}
