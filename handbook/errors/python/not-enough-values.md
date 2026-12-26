---
title: Python got fewer values than names
match: '\bValueError: not enough values to unpack'
example: 'ValueError: not enough values to unpack (expected 2, got 1)'
links:
  - https://docs.python.org/3/tutorial/datastructures.html#tuples-and-sequences
---

## Cause
The left side has more names than the right side has values. In
`name, age = line.split(",")`, one line has no comma. Often it is an empty line at the
end of a file.

## Fix
1. Print the value before the line that fails: `print(repr(line))`
2. Skip empty lines:
   ```python
   for line in file:
       if not line.strip():
           continue
       name, age = line.strip().split(",")
   ```
3. If a part can be missing, use `partition`, which always gives three parts:
   `name, _, age = line.partition(",")`
