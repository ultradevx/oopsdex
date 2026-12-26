---
title: An nginx setting has too many or too few values
match: 'invalid number of arguments in "'
example:
  - 'nginx: [emerg] invalid number of arguments in "root" directive in /etc/nginx/conf.d/default.conf:3'
  - 'nginx: [emerg] invalid number of arguments in "proxy_set_header" directive in /etc/nginx/conf.d/default.conf:3'
links: https://nginx.org/en/docs/beginners_guide.html#conf_structure
---

## Cause
Most of the time, the `;` at the end of a line is missing. Then nginx reads the next line
as part of the same setting. A space in a path or an empty variable can cause it too.

## Fix
1. Open the file at the line in the message. Look at that line and the ones above it, and
   add the missing `;`: `root /var/www/html;`
2. If a path has a space, put it in quotes: `root "/var/www/my site";`
3. If `envsubst` wrote the file, look for an empty value, like `proxy_set_header Host ;`.
   It also replaces nginx's own variables, like `$host`. Name only the ones you want:
   `envsubst '$PORT' < nginx.template > nginx.conf`
4. Check the file with `sudo nginx -t`. If it's fine, load it: `sudo nginx -s reload`.
