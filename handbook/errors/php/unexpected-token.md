---
title: PHP found something it didn't expect in the code
match: '(?:Parse error|ParseError): +syntax error, unexpected (?:token |identifier|variable|integer|double-quoted|single-quoted|'')'
example: 'PHP Parse error:  syntax error, unexpected token "}", expecting ";"'
links:
  - https://www.php.net/manual/en/language.basic-syntax.instruction-separation.php
---

## Cause
PHP can't read the file, so none of it runs. Mostly a `;`, a bracket or a quote is missing
just before the place in the message. New syntax in an old PHP gives the same error.
Older PHP versions say it without the word `token`.

## Fix
1. Look at the line in the message and at the line before it:
   ```php
   $a = 1;
   echo $a;
   ```
2. Check a file without running it: `php -l index.php`
3. Compare your PHP version with the one the code needs: `php -v`
