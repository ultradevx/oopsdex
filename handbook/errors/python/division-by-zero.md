---
title: Python tried to divide by zero
match: 'ZeroDivisionError: division by zero'
example: 'ZeroDivisionError: division by zero'
links: https://docs.python.org/3/library/exceptions.html#ZeroDivisionError
---

## Cause
The number after `/` is zero. For example, `sum(values) / len(values)` fails
for an empty list because `len(values)` is zero.

## Fix
1. If an empty list is allowed, check it before dividing. You can use `None`
   to mean there is no average.
   ```python
   average = sum(values) / len(values) if values else None
   ```
   This gives `None` for `[]` and `0.0` for `[-2, 2]`. Checking `sum(values)`
   would miss the difference.
2. If you expected a nonzero divisor, check how it got its value. For example,
   a filter may have removed every item from the list.
