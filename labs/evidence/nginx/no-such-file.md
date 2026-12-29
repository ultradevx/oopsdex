# nginx doesn't find a file

Tested on 2026-12-29 with nginx 1.31.11.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write conf.d/default.conf <<E
server {
  listen 127.0.0.1:$PORT;
  location / {
    root html;
  }
}
E
nginx
````

## 2. Run the app
````sh
# Somebody reloads a page of a React app. Only the browser knows this address.
page /about --fail || { cat error.log; return 1; }
````

It fails with the real error:
````text
curl: (22) The requested URL returned error: 404
2026/12/29 08:42:52 [error] 4917#4917: *1 open() "/app/html/about" failed (2: No such file or directory), client: 127.0.0.1, server: , request: "GET /about HTTP/1.1", host: "127.0.0.1:19810"
````

## 3. What Oopsdex says
````text
❌ nginx doesn't find a file
   open() "/app/html/about" failed (2: No such file or directory), client: 127.0.0.1, server: , request: "GET /about HTTP/1.1", host: "127.0.0.1:19810"
````

## 4. Apply the fix
````sh
sed -i 's#root html;#& try_files $uri /index.html;#' conf.d/default.conf
nginx -s reload
sleep 1
````

## 5. Run it again
The error is gone:
````text
<h1>Welcome</h1>
````
