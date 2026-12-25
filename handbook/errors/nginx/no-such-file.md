---
title: nginx doesn't find a file
match: 'open\(\) "[^"]+" failed \(2: No such file or directory\)'
example:
  - '[error] 7#7: *1 open() "/usr/share/nginx/html/about" failed (2: No such file or directory)'
  - 'nginx: [emerg] open() "/etc/nginx/shop.conf" failed (2: No such file or directory)'
links:
  - https://nginx.org/en/docs/http/ngx_http_core_module.html#try_files
  - https://nginx.org/en/docs/http/ngx_http_core_module.html#alias
---

## Cause
The path in the message is where nginx really looked, and there is no such file. The
visitor gets a 404. Often `root` is wrong, or the address belongs to a page of your
React or Vue app, which isn't a file.

## Fix
1. Compare the path in the message with the place where your files really are. In
   Docker, look inside the container:
   `docker compose exec nginx ls /usr/share/nginx/html`
2. If a page of your React or Vue app works until you reload it, send `index.html` for
   every address that isn't a file:
   ```nginx
   location / {
     try_files $uri /index.html;
   }
   ```
3. `root` adds the whole address to the folder, and `alias` replaces the part of
   `location`. For `/img/a.png`, both of these read `/var/www/img/a.png`:
   ```nginx
   location /img/ { root /var/www; }
   location /img/ { alias /var/www/img/; }
   ```
   With `alias`, end both with `/`. Otherwise nginx looks for `/var/www/imga.png`.
4. If the line starts with `[emerg]`, a file from your settings is missing, for example
   after `include`. nginx doesn't start until the path is right.
5. If the file is `nginx.pid`, nginx isn't running, so it can't load new settings. Start
   it: `sudo nginx`

If it's only `favicon.ico`, or strange addresses like `/wp-login.php` that you never
had, your website is fine. Bots try such addresses everywhere.
