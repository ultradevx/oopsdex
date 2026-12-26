---
title: PHP can't open a required file
match: 'Failed opening required '
example: 'PHP Fatal error:  Uncaught Error: Failed opening required ''config.php'''
links:
  - https://www.php.net/manual/en/function.require.php
---

## Cause
`require` points to a file that PHP can't find or read. A relative path depends on where
the script was started, not on where the file is.

## Fix
1. Build the path from the current file's folder:
   ```php
   require __DIR__ . '/config.php';
   ```
2. Check the name, including capital letters. Linux sees `Config.php` and `config.php`
   as two files.
3. If the file is `vendor/autoload.php`, install the packages: `composer install`
