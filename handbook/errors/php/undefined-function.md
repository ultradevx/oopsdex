---
title: PHP doesn't know this function
match: 'Call to undefined function '
example: 'PHP Fatal error:  Uncaught Error: Call to undefined function mb_strlen()'
links:
  - https://www.php.net/manual/en/install.pecl.windows.php#install.pecl.windows.loading
---

## Cause
PHP has no function with this name. The name has a typo, the file that defines it wasn't
loaded, or a PHP extension is switched off: `mb_strlen` needs `mbstring`, and
`curl_init` needs `curl`. `mysql_connect` was removed in PHP 7.

## Fix
1. List the extensions that are on: `php -m`
2. Turn the missing one on in `php.ini`, for example `extension=mbstring`, then restart
   the web server. On Ubuntu, install it: `sudo apt install php-mbstring`
3. For your own function, load its file first: `require_once __DIR__ . '/helpers.php';`
4. Replace `mysql_*` functions with `mysqli` or PDO.
