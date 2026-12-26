---
title: Python can't understand this line
match: '\bSyntaxError: invalid syntax\b'
example:
  - 'SyntaxError: invalid syntax'
links:
  - https://docs.python.org/3/tutorial/errors.html#syntax-errors
---

## Cause
Python can't read the code, so nothing has run yet. Often a comma, bracket or quote is
missing, sometimes in the line before the one in the message. Other reasons are a
`pip install` typed inside of Python, or new syntax such as `match` in an old Python.

## Fix
1. Look at the line in the message and at the line before it. `x = [1 2]` needs a comma:
   `x = [1, 2]`
2. If the line is `pip install ...`, leave Python with `exit()` and run it in the
   terminal.
3. Check your version with `python --version`. `match` needs Python 3.10 or newer.
4. If you can't find it, remove half of the code, run it again, and narrow it down.
