# A line of the nginx settings is at the wrong place

Tested on 2026-12-30 with nginx 1.31.11.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
nginx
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

## 4. Step 1 of the fix

> 1. The number at the end of the message is the line. Compare it with this order:
>    ```nginx
>    events {}
>    http {
>      server {
>        listen 80;
>        location / {
>          proxy_pass http://127.0.0.1:3000;
>        }
>      }
>    }
>    ```

````sh
# The old file has the right order. Put the server into its http { }.
sed -i -e '/include/ { r nginx.conf' -e 'd; }' nginx.conf.old
mv nginx.conf.old nginx.conf
cat nginx.conf
nginx -s reload
````

Ran with nginx 1.31.11.
The error is gone:
````text
nginx: the configuration file /app/nginx.conf syntax is ok
nginx: configuration file /app/nginx.conf test is successful
````

## 5. Steps 2 and 5 of the fix

> 2. If your file starts with `server {`, don't save it as `/etc/nginx/nginx.conf`. Put it
>    into `/etc/nginx/conf.d/`, for example as `default.conf`. In a Dockerfile:
>    `COPY nginx.conf /etc/nginx/conf.d/default.conf`

> 5. Check the settings before you load them: `sudo nginx -t`

````sh
# A file that starts with "server" belongs into conf.d.
mv nginx.conf conf.d/default.conf
mv nginx.conf.old nginx.conf
nginx -t
nginx -s reload
````

Ran with nginx 1.31.11.
The error is gone:
````text
nginx: the configuration file /app/nginx.conf syntax is ok
nginx: configuration file /app/nginx.conf test is successful
````
