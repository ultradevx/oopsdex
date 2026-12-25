---
title: Python doesn't know this name
match: 'NameError: name ''[^'']+'' is not defined'
example: 'NameError: name ''total'' is not defined'
links:
  - https://docs.python.org/3/library/exceptions.html#NameError
  - https://docs.python.org/3/tutorial/classes.html#python-scopes-and-namespaces
---

## Cause
The code uses a name that doesn't exist at this moment. Often it's a typing mistake, a
missing import, or a text without quotes.

## Fix
1. Compare the name letter by letter, also the capital letters. `true` and `null` are from
   other languages. In Python, they are `True` and `None`.
2. If it's a text, put quotes around it: `print("hello")`
3. If it belongs to a package, import it at the top of the file: `import json`
   After `import numpy as np`, only `np` works, and `numpy` doesn't.
4. Python reads a file from top to bottom. Write a function above the line that calls it.
5. A variable from inside a function doesn't exist outside. Give it back with `return`:
   ```python
   def add(prices):
       total = sum(prices)
       return total

   total = add([5, 7])
   ```
6. In a method, write `self.` in front of the values of the object: `self.name`
7. In a notebook, first run the cell that creates the name. After a restart, all are gone.
