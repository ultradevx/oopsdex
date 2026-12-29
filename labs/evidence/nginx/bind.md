# nginx can't listen on this address

Tested on 2026-12-29 with nginx 1.31.11.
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
page / | shows Welcome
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

## 4. Apply the fix
````sh
ss -ltnp "sport = :$PORT"
kill "$(cat ../app.pid)" # nobody needs the other program
while answers; do sleep 0.1; done
````

## 5. Run it again
The error is gone:
````text
<h1>Welcome</h1>
````
