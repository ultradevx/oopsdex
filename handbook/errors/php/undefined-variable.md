---
title: PHP variable has no value here
match: '\bUndefined variable:? +\$?\w'
example:
  - 'PHP Warning:  Undefined variable $name in index.php on line 7'
  - 'PHP Notice:  Undefined variable: name in index.php on line 7'
links:
  - https://www.php.net/manual/en/language.variables.scope.php
---

## Cause
The variable was never set where it is read. It has a typo, it is set only inside an
`if`, or it is used in a function, which doesn't see variables from outside.

## Fix
1. Check the spelling, and set it before the `if`: `$name = '';`
2. Pass it into the function:
   ```php
   function greet($name) {
       echo $name;
   }
   greet($name);
   ```
3. In Laravel, give it to the view: `return view('posts', ['name' => $name]);`
