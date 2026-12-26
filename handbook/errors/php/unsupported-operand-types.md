---
title: PHP can't do math with these two types
match: '\bUnsupported operand types'
example: 'PHP Fatal error:  Uncaught TypeError: Unsupported operand types: array + int'
links:
  - https://www.php.net/manual/en/language.operators.arithmetic.php
---

## Cause
One side of a calculation is a type that can't be used in math, mostly an array where one
number was expected. The message shows both types.

## Fix
1. See what each value is: `var_dump($total);`
2. Take one value from the list: `$total[0] + 5`
3. Or use a number made from the list:
   ```php
   array_sum($prices) + 5;
   count($items) + 5;
   ```
