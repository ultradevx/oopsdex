---
title: A line of the nginx settings is at the wrong place
match: '"\w+" directive is not allowed here in'
example:
  - 'nginx: [emerg] "server" directive is not allowed here in /etc/nginx/nginx.conf:1'
  - 'nginx: [emerg] "location" directive is not allowed here in /etc/nginx/nginx.conf:24'
links: https://nginx.org/en/docs/beginners_guide.html#conf_structure
---

## Cause
Each setting of nginx has its place: `server` belongs inside `http`, `location` inside
`server`, and `proxy_pass` inside `location`. This line is somewhere else. Often a small
file was copied over the whole `nginx.conf`, or a `{` or `}` is missing or too much.

## Fix
1. The number at the end of the message is the line. Compare it with this order:
   ```nginx
   events {}
   http {
     server {
       listen 80;
       location / {
         proxy_pass http://127.0.0.1:3000;
       }
     }
   }
   ```
2. If your file starts with `server {`, don't save it as `/etc/nginx/nginx.conf`. Put it
   into `/etc/nginx/conf.d/`, for example as `default.conf`. In a Dockerfile:
   `COPY nginx.conf /etc/nginx/conf.d/default.conf`
3. A file in `conf.d` is already inside `http`. If it has its own `http { }` or
   `events { }` around `server`, delete them there.
4. If the line itself looks right, count the `{` and `}` above it. The mistake is often
   many lines before the one in the message.
5. Check the settings before you load them: `sudo nginx -t`
