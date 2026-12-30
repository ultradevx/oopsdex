# nginx doesn't know a word in its settings

Tested on 2026-12-30 with nginx 1.31.11.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
start_app $((PORT + 1))
nginx
write conf.d/default.conf <<E
server {
  listen 127.0.0.1:$PORT;
  location / {
    proxy_pas http://127.0.0.1:$((PORT + 1));
  }
}
E
````

## 2. Run the app
````sh
nginx -t
````

It fails with the real error:
````text
nginx: [emerg] unknown directive "proxy_pas" in /app/conf.d/default.conf:4
nginx: configuration file /app/nginx.conf test failed
````

## 3. What Oopsdex says
````text
❌ nginx doesn't know a word in its settings
   unknown directive "proxy_pas" in /app/conf.d/default.conf:4
````

## 4. Steps 1 and 5 of the fix

> 1. Go to the line at the end of the message, and compare the word with the list of all
>    settings: https://nginx.org/en/docs/dirindex.html

> 5. Check the settings before you load them: `sudo nginx -t`

````sh
sed -i 's/proxy_pas /proxy_pass /' conf.d/default.conf
nginx -t
nginx -s reload
````

Ran with nginx 1.31.11.
The error is gone:
````text
nginx: the configuration file /app/nginx.conf syntax is ok
nginx: configuration file /app/nginx.conf test is successful
````
