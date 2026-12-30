# The server in front gets no answer from your app (502)

Tested on 2026-12-30 with Node.js 26.15.1, express 5.3.0, axios 1.23.0, express-rate-limit 8.7.6, nginx 1.24.0.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write app.js <<'E'
import express from 'express';

export const app = express();
app.get('/api/posts', (req, res) => res.send('All posts'));
E
write request.js <<'E'
export const request = { path: '/api/posts' };
E
# nginx looks for the app on a port where nothing listens.
start_nginx $((PORT + 2))
````

## 2. Run the app
````sh
ask_through_nginx
````

It fails with the real error:
````text
AxiosError: Request failed with status code 502
2026/12/30 18:41:20 [error] 6022#6022: *1 connect() failed (111: Connection refused) while connecting to upstream, client: 127.0.0.1, server: , request: "GET /api/posts HTTP/1.1", upstream: "http://127.0.0.1:27424/api/po
````

## 3. What Oopsdex says
````text
❌ The server in front gets no answer from your app (502)
   Request failed with status code 502
````

## 4. Step 3 of the fix

> 3. Compare this address with the port of your app. In the settings of nginx, it's here:
>    `proxy_pass http://127.0.0.1:3000;`

````sh
# The app listens on the next port.
sed -i "s#proxy_pass .*#proxy_pass http://127.0.0.1:$((PORT + 1));#" nginx.conf
nginx -s reload
sleep 1
````

Ran with Node.js 26.15.1, express 5.3.0, nginx 1.24.0.
The error is gone:
````text
200 All posts
````
