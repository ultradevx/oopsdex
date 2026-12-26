---
title: PHP foreach got something that isn't a list
match: 'foreach\(\) argument must be of type array\|object|Invalid argument supplied for foreach'
example:
  - 'PHP Warning:  foreach() argument must be of type array|object, null given'
  - 'Warning: Invalid argument supplied for foreach()'
links:
  - https://www.php.net/manual/en/control-structures.foreach.php
---

## Cause
`foreach` needs a list, but the value is something else, often `null` or `false`. A query
or a function failed, or a key in the data doesn't exist. Before PHP 8 the message was
`Invalid argument supplied for foreach()`.

## Fix
1. See what the value is: `var_dump($items);`
2. Fix the place that fills it, such as a failed query or a wrong key.
3. If it can be empty on purpose, give an empty list:
   ```php
   foreach ($items ?? [] as $item) {
   ```
   `??` covers `null`, not `false`. For that, check with `is_array($items)`.
