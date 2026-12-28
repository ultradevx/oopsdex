---
title: Apache does not allow access to the folder
match: 'AH01630: client denied by server configuration'
example: 'AH01630: client denied by server configuration: /var/www/shop/'
links: https://httpd.apache.org/docs/2.4/howto/access.html
---

## Cause
The settings for this folder don't allow the visitor in, so they get a 403. Since Apache
2.4 a folder needs `Require all granted`, and old `Allow from all` lines aren't enough.

## Fix
1. Find the path named in the log line.
2. Allow it in the site's settings:
   `<Directory /var/www/shop>`, then `Require all granted`, then `</Directory>`
3. Look for `Require all denied` in `.htaccess` files in that folder or above it.
4. Restart Apache. Don't open folders that should stay private.
