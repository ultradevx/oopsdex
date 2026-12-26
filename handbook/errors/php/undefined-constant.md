---
title: PHP constant isn't defined
match: '(?:Undefined constant ["'']|Use of undefined constant )'
example:
  - 'PHP Fatal error:  Uncaught Error: Undefined constant "DB_HOST" in config.php:4'
  - 'PHP Warning:  Use of undefined constant DB_HOST - assumed ''DB_HOST'''
links:
  - https://www.php.net/manual/en/language.constants.php
---

## Cause
PHP reads the name as a constant, but none was defined. Often a `$` or quotes are missing,
or the file with `define` wasn't loaded. Before PHP 8 this was only a warning.

## Fix
1. Put quotes around array keys: `$_GET['name']`, not `$_GET[name]`
2. Add the missing `$` if you meant a variable: `$total`
3. Load the file that defines the constant before you use it:
   ```php
   require_once __DIR__ . '/config.php';
   ```
4. Or define it: `define('DB_HOST', 'localhost');`
