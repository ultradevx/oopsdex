---
title: Apache doesn't know its server name
match: 'AH00558: [^\n]{0,40}Could not reliably determine'
example: 'AH00558: apache2: Could not reliably determine the server''s fully qualified domain name, using 127.0.1.1. Set the ''ServerName'' directive globally to suppress this message'
links: https://httpd.apache.org/docs/2.4/mod/core.html#servername
---

## Cause
No `ServerName` is set, so Apache guesses one. It's only a notice: Apache still starts.

## Fix
1. Add `ServerName localhost` to the main settings (`apache2.conf` or `httpd.conf`).
2. Check the settings: `apachectl configtest`
3. Restart Apache. If it still doesn't start, the reason is in another line of the log.
