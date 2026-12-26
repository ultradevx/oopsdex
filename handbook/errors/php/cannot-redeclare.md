---
title: PHP function is defined twice
match: 'Cannot redeclare (?:function )?[\w\\]+\('
example: 'PHP Fatal error:  Cannot redeclare format_price() (previously declared in a.php:3)'
links:
  - https://www.php.net/manual/en/function.require-once.php
---

## Cause
PHP reads a function with the same name a second time. The same file is included twice,
or two files each define it. The message shows where it was declared first.

## Fix
1. Include files that hold functions with `require_once`:
   ```php
   require_once __DIR__ . '/helpers.php';
   ```
2. If two files define the name, delete one or rename it.
3. Don't declare a named function inside a loop or inside another function that runs more
   than once.
