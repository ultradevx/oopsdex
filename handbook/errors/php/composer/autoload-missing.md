---
title: The folder vendor is missing
match: 'require(?:_once)?\([^)]*vendor[\\/]autoload\.php\): [Ff]ailed to open stream'
example: 'PHP Warning:  require(/var/www/shop/vendor/autoload.php): Failed to open stream: No such file or directory in /var/www/shop/artisan on line 18'
links:
  - https://getcomposer.org/doc/01-basic-usage.md
  - https://getcomposer.org/doc/03-cli.md#install-i
---

## Cause
The libraries of this project aren't there yet. They are in the folder `vendor`, and that
isn't in Git. Composer makes it.

## Fix
1. Go to the folder with `composer.json`, and run:
   `composer install`
   On a server, use `composer install --no-dev --optimize-autoloader`
2. If this stops with an error, `vendor` isn't complete. Fix that error first. Often a PHP
   extension is missing.
3. If `composer` isn't found, install it from https://getcomposer.org/download/
4. If `vendor` is there, compare the path in the message with the real one. If you moved
   the file, the path in `require` has to change too.
5. In Docker, a volume over the project folder hides the `vendor` of the image. Run
   `composer install` in the running container, or give `vendor` its own volume.

Use `install`, not `update`. `update` takes newer versions than the ones in
`composer.lock`, and they may not fit.
