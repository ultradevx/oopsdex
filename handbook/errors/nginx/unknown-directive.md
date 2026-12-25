---
title: nginx doesn't know a word in its settings
match: 'unknown directive "'
example:
  - 'nginx: [emerg] unknown directive "proxy_pas" in /etc/nginx/conf.d/default.conf:7'
  - 'nginx: [emerg] unknown directive "//" in /etc/nginx/conf.d/default.conf:4'
links:
  - https://nginx.org/en/docs/dirindex.html
  - https://nginx.org/en/docs/ngx_core_module.html#load_module
---

## Cause
The word in quotes isn't a setting that this nginx knows. Often it's a typing mistake,
or a comment that starts with `//`. Some settings also need a module that isn't
installed.

## Fix
1. Go to the line at the end of the message, and compare the word with the list of all
   settings: https://nginx.org/en/docs/dirindex.html
2. A comment starts with `#`, and not with `//`.
3. For a setting like `brotli`, nginx needs an extra module. This shows what yours was
   built with: `nginx -V`. After you installed the module, load it in the first line of
   `nginx.conf`, with the path of your system:
   `load_module modules/ngx_http_brotli_filter_module.so;`
4. If the word looks right and is the first one of the file, there is a hidden character
   in front of it (BOM). Save the file as "UTF-8", and not as "UTF-8 with BOM".
5. Check the settings before you load them: `sudo nginx -t`
