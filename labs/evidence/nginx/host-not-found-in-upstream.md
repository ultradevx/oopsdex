# nginx doesn't find the server that it should pass requests to

Tested on 2026-12-29 with nginx 1.31.11.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
start_app $((PORT + 1))
write conf.d/default.conf <<E
server {
  listen 127.0.0.1:$PORT;
  location / {
    # The name of a service in Docker, but this nginx doesn't run in Docker.
    proxy_pass http://app:$((PORT + 1));
  }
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
nginx: [emerg] host not found in upstream "app" in /app/conf.d/default.conf:5
````

## 3. What Oopsdex says
````text
❌ nginx doesn't find the server that it should pass requests to
   host not found in upstream "app" in /app/conf.d/default.conf:5
````

## 4. Apply the fix
````sh
sed -i 's#http://app:#http://127.0.0.1:#' conf.d/default.conf
````

## 5. Run it again
The error is gone:
````text
<h1>Welcome</h1>
````
