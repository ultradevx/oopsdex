# A line of the nginx settings is at the wrong place

Tested on 2026-12-29 with nginx 1.31.11.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
cp nginx.conf nginx.conf.old
write nginx.conf <<E
server {
  listen 127.0.0.1:$PORT;
  root html;
}
E
````

## 2. Run the app
````sh
nginx -t
````

It fails with the real error:
````text
nginx: [emerg] "server" directive is not allowed here in /app/nginx.conf:1
nginx: configuration file /app/nginx.conf test failed
````

## 3. What Oopsdex says
````text
❌ A line of the nginx settings is at the wrong place
   "server" directive is not allowed here in /app/nginx.conf:1
````

## 4. Apply the fix
````sh
# A file that starts with "server" belongs into conf.d.
mv nginx.conf conf.d/default.conf
mv nginx.conf.old nginx.conf
````

## 5. Run it again
The error is gone:
````text
nginx: the configuration file /app/nginx.conf syntax is ok
nginx: configuration file /app/nginx.conf test is successful
````
