---
title: Python can't compare these two types
match: '\bTypeError: ''[<>]=?'' not supported between instances of '
example: 'TypeError: ''<'' not supported between instances of ''str'' and ''int'''
links:
  - https://docs.python.org/3/library/stdtypes.html#comparisons
---

## Cause
Python can't say which is bigger, for example a text or `None` compared with a number.
It also happens in `sorted()` and `max()` when a list has mixed values. Values from
`input()`, a CSV file or an environment variable are always text.

## Fix
1. Turn the text into a number before you compare: `if int(age) < 18:`
2. Sort mixed numbers and texts by their number: `sorted(values, key=int)`
3. Leave out `None` first:
   ```python
   biggest = max(x for x in values if x is not None)
   ```
