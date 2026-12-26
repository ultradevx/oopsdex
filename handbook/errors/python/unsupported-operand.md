---
title: Python can't use this operator on these types
match: '\bTypeError: unsupported operand type\(s\) for '
example: 'TypeError: unsupported operand type(s) for +: ''int'' and ''str'''
links:
  - https://docs.python.org/3/library/stdtypes.html
---

## Cause
The two values can't be combined this way, for example a number and a text. The message
names both types. `input()` always returns a text. `NoneType` often means that a
function has no `return`.

## Fix
1. Turn the text into a number: `total = 1 + int("2")`
2. With input: `age = int(input("Age: "))`
3. To join them as text, use an f-string: `f"You have {count} items"`
4. If one type is `NoneType`, add the missing `return` to the function that made the
   value.
