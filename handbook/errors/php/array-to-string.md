---
title: PHP can't print a list as text
match: '\bArray to string conversion'
example: 'PHP Warning:  Array to string conversion in checkout.php on line 12'
links:
  - https://www.php.net/manual/en/language.types.string.php#language.types.string.casting
---

## Cause
An array is used where text is needed, such as with `echo` or `.`. PHP prints the word
`Array` instead of the values. Before PHP 8 this was a `Notice`.

## Fix
1. See what is inside: `print_r($items);`
2. Join the values into one text:
   ```php
   echo 'Items: ' . implode(', ', $items);
   ```
3. If you want one value, name its key: `echo $user['name'];`
4. For an API answer, send JSON: `echo json_encode($items);`
