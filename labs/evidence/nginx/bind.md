# nginx can't listen on this address

Tested on 2026-12-30 with nginx 1.31.11.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
start_app $PORT # another program has the port
write conf.d/default.conf <<E
server {
  listen 127.0.0.1:$PORT;
  root html;
}
E
````

## 2. Run the app
````sh
nginx
# The other program shows the same website, so check that nginx answers.
curl -sS --include "$(sed -n 's/.*listen \(.*\);/\1/p' conf.d/default.conf)" | shows 'Server: nginx'
````

It fails with the real error:
````text
nginx: [emerg] bind() to 127.0.0.1:19804 failed (98: Address already in use)
nginx: [emerg] bind() to 127.0.0.1:19804 failed (98: Address already in use)
nginx: [emerg] bind() to 127.0.0.1:19804 failed (98: Address already in use)
nginx: [emerg] bind() to 127.0.0.1:19804 failed (98: Address already in use)
nginx: [emerg] bind() to 127.0.0.1:19804 failed (98: Address already in use)
nginx: [emerg] still could not bind()
````

## 3. What Oopsdex says
````text
❌ nginx can't listen on this address
   bind() to 127.0.0.1:19804 failed (98: Address already in use)
````

## 4. Steps 1 and 4 of the fix

> 1. Find the program that has the port, here 80: `sudo ss -ltnp | grep ':80 '`

> 4. If you need both, give nginx another port: `listen 8080;`

````sh
ss -ltnp | grep ":$PORT "
sed -i "s/listen .*/listen 127.0.0.1:$((PORT + 1));/" conf.d/default.conf
````

Ran with nginx 1.31.11.
The error is gone:
````text
HTTP/1.1 200 OK
Server: nginx/1.31.11
Date: Wed, 30 Dec 2026 22:21:49 GMT
Content-Type: text/html
Content-Length: 17
Last-Modified: Wed, 30 Dec 2026 22:21:46 GMT
Connection: keep-alive
ETag: "6b3583fa-11"
Accept-Ranges: bytes
<h1>Welcome</h1>
````
