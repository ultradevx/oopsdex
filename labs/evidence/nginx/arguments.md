# An nginx setting has too many or too few values

Tested on 2026-12-30 with nginx 1.31.11.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
nginx
write conf.d/default.conf <<E
server {
  listen 127.0.0.1:$PORT;
  root html
  index index.html;
}
E
````

## 2. Run the app
````sh
nginx -t
````

It fails with the real error:
````text
nginx: [emerg] invalid number of arguments in "root" directive in /app/conf.d/default.conf:4
nginx: configuration file /app/nginx.conf test failed
````

## 3. What Oopsdex says
````text
❌ An nginx setting has too many or too few values
   invalid number of arguments in "root" directive in /app/conf.d/default.conf:4
````

## 4. Steps 1 and 4 of the fix

> 1. Open the file at the line in the message. Look at that line and the ones above it, and
>    add the missing `;`: `root /var/www/html;`

> 4. Check the file with `sudo nginx -t`. If it's fine, load it: `sudo nginx -s reload`.

````sh
# The line above the one in the message has no ";" at its end.
sed -i 's/root html$/root html;/' conf.d/default.conf
nginx -t
nginx -s reload
````

Ran with nginx 1.31.11.
The error is gone:
````text
nginx: the configuration file /app/nginx.conf syntax is ok
nginx: configuration file /app/nginx.conf test is successful
````
