---
title: Python list has no element at this position
match: '\bIndexError: list index out of range'
example: 'IndexError: list index out of range'
links:
  - https://docs.python.org/3/tutorial/introduction.html#lists
---

## Cause
The code asks for a position that the list doesn't have. The first element is number 0,
so the last one is `len(items) - 1`. The list can also be empty.

## Fix
1. Print the list and its length before the line that fails: `print(len(items), items)`
2. For the last element, use `items[-1]`, not `items[len(items)]`.
3. If the list can be empty, check it first:
   ```python
   first = items[0] if items else None
   ```
4. With command line arguments, `sys.argv[1]` fails when you give none. Check
   `len(sys.argv) > 1`.
