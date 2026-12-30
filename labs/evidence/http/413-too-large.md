# The request is larger than the server allows (413)

Tested on 2026-12-30 with Node.js 26.15.1, express 5.3.0, axios 1.23.0, express-rate-limit 8.7.6, nginx 1.24.0.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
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
````

## 2. Run the app
````sh
ask_through_nginx
````

It fails with the real error:
````text
AxiosError: Request failed with status code 413
2026/12/30 18:41:07 [error] 4091#4091: *1 client intended to send too large body: 1200012 bytes, client: 127.0.0.1, server: , request: "POST /api/photos HTTP/1.1", host: "127.0.0.1:27412"
````

## 3. What Oopsdex says
````text
❌ The request is larger than the server allows (413)
   Request failed with status code 413
````

## 4. Steps 1 and 2 of the fix

> 1. nginx allows 1 MB. If its log says `client intended to send too large body`, write a
>    higher limit into `server { }`, and load the settings again with `nginx -s reload`:
>    `client_max_body_size 20m;`

> 2. Express allows 100 KB of JSON. Give it more where you need it:
>    `app.use(express.json({ limit: "5mb" }));`

````sh
# With only one of the two, the other limit still answers 413.
sed -i 's/server {/&\n      client_max_body_size 20m;/' nginx.conf
nginx -s reload
sleep 1
sed -i 's/express.json()/express.json({ limit: "5mb" })/' app.js
````

Ran with Node.js 26.15.1, express 5.3.0, nginx 1.24.0.
The error is gone:
````text
200 Got a photo of 900000 bytes
````

## 5. Step 4 of the fix

> 4. Send less. Make photos smaller before the upload, and send files with `FormData`. As
>    text inside JSON (Base64), a file gets a third larger.

````sh
write request.js <<'E'
const photo = Buffer.alloc(900_000);
const body = new FormData();
body.append('photo', new Blob([photo]));
export const request = { method: 'POST', path: '/api/photos', body };
E
````

Ran with Node.js 26.15.1, express 5.3.0, nginx 1.24.0.
The error is gone:
````text
200 Got a photo of 900000 bytes
````
