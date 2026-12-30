# The server in front waited too long for your app (504)

Tested on 2026-12-30 with Node.js 26.15.1, express 5.3.0, axios 1.23.0, express-rate-limit 8.7.6, nginx 1.24.0.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write app.js <<'E'
import express from 'express';

export const app = express();
const url = `http://127.0.0.1:${process.env.PORT}/slow`;
app.get('/slow', (req, res) => setTimeout(() => res.send('sunny'), 10_000)); // like the API of somebody else
app.get('/api/weather', async (req, res) => {
  const answer = await fetch(url);
  res.send(`The weather is ${await answer.text()}`);
});
E
write request.js <<'E'
export const request = { path: '/api/weather' };
E
# Without this setting, nginx waits 60 seconds. That would only waste time here.
start_nginx $((PORT + 1)) 'proxy_read_timeout 7s;'
````

## 2. Run the app
````sh
ask_through_nginx
````

It fails with the real error:
````text
AxiosError: Request failed with status code 504
2026/12/30 18:41:57 [error] 7776#7776: *1 upstream timed out (110: Connection timed out) while reading response header from upstream, client: 127.0.0.1, server: , request: "GET /api/weather HTTP/1.1", upstream: "http://1
````

## 3. What Oopsdex says
````text
❌ The server in front waited too long for your app (504)
   Request failed with status code 504
````

## 4. Step 4 of the fix

> 4. If your app waits for another API, stop after a few seconds and show a clear message:
>    `await fetch(url, { signal: AbortSignal.timeout(5000) })`

````sh
sed -i "s/const answer = .*/let answer;\n\
  try {\n\
    answer = await fetch(url, { signal: AbortSignal.timeout(5000) });\n\
  } catch {\n\
    return res.send('We cannot show the weather right now');\n\
  }/" app.js
````

Ran with Node.js 26.15.1, express 5.3.0, nginx 1.24.0.
The error is gone:
````text
200 We cannot show the weather right now
````

## 5. Step 6 of the fix

> 6. Only then give it more time in nginx: `proxy_read_timeout 120s;`
>    For PHP, it's `fastcgi_read_timeout`.

````sh
sed -i 's/proxy_read_timeout .*/proxy_read_timeout 120s;/' nginx.conf
nginx -s reload
sleep 1
````

Ran with Node.js 26.15.1, express 5.3.0, nginx 1.24.0.
The error is gone:
````text
200 The weather is sunny
````
