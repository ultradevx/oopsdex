---
title: nginx can't listen on this address
match: 'bind\(\) to \S+ failed'
example:
  - 'nginx: [emerg] bind() to 0.0.0.0:80 failed (98: Address already in use)'
  - 'nginx: [emerg] bind() to 0.0.0.0:80 failed (13: Permission denied)'
links:
  - https://nginx.org/en/docs/beginners_guide.html#control
  - https://nginx.org/en/docs/http/ngx_http_core_module.html#listen
---

## Cause
With `98: Address already in use`, another program has this port. Often it's Apache, or
an nginx that already runs. With `13: Permission denied`, nginx may not use the port: on
Linux, ports below 1024 need more rights.

## Fix
1. Find the program that has the port, here 80: `sudo ss -ltnp | grep ':80 '`
2. If it's nginx, it already runs. Don't start it again. Load the new settings instead:
   `sudo nginx -s reload`
3. If it's another program that you don't need, stop it. For Apache on Ubuntu:
   `sudo systemctl stop apache2`
   After a restart of the computer, it's back. To change that:
   `sudo systemctl disable apache2`
4. If you need both, give nginx another port: `listen 8080;`
5. For `Permission denied`, start nginx with `sudo`, or use a port from 1024 on. In a
   Docker container without root rights, use `listen 8080;` inside, and publish it with
   `80:8080`.
