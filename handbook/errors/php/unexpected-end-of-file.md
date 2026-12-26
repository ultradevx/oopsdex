---
title: PHP reached the end of the file too early
match: 'syntax error, unexpected end of file'
example: 'PHP Parse error:  syntax error, unexpected end of file in index.php on line 81'
links:
  - https://www.php.net/manual/en/control-structures.alternative-syntax.php
---

## Cause
Something was opened and never closed, so PHP only notices it at the end of the file.
Often an `endif` or `endforeach` is missing. In Laravel Blade, look for a missing
`@endif` or `@endforeach`. A missing `}` can say `Unclosed '{'` in newer PHP.

## Fix
1. Close every block:
   ```php
   if ($show):
       echo 'Hello';
   endif;
   ```
2. In Blade, check that each `@if` and `@foreach` has its `@end...` line.
3. Use an editor that highlights matching brackets, and check with `php -l index.php`.
