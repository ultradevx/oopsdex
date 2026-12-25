---
title: nginx doesn't find the server that it should pass requests to
match: 'host not found in upstream "'
example:
  - 'nginx: [emerg] host not found in upstream "app" in /etc/nginx/conf.d/default.conf:12'
  - 'nginx: [emerg] host not found in upstream "app:3000" in /etc/nginx/nginx.conf:3'
links:
  - https://nginx.org/en/docs/http/ngx_http_proxy_module.html#proxy_pass
  - https://docs.docker.com/compose/how-tos/networking/
  - https://docs.docker.com/compose/how-tos/startup-order/
---

## Cause
nginx looks up the names after `proxy_pass` and `upstream` when it starts. Nobody knows
this name, so nginx doesn't start at all. In Docker, the other container often isn't
running yet, or has another name.

## Fix
1. Compare the name with your compose file. It must be the name of the service, and the
   port is the one inside the container: `proxy_pass http://app:3000;`
2. Check that the other container runs: `docker compose ps -a`. If it has stopped, read
   its log first: `docker compose logs app`
3. Let nginx start after it, in your compose file:
   ```yaml
   services:
     nginx:
       depends_on:
         - app
   ```
4. Both must be in the same network. In one compose file they are, unless you wrote
   `networks:` yourself. Containers from two compose files don't know each other.
5. If nginx doesn't run in Docker, it doesn't know the names of your services. Publish the
   port of the app, and use `proxy_pass http://127.0.0.1:3000;`
