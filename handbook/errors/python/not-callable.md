---
title: Python can't call this value like a function
match: 'TypeError: ''[^'']+'' object is not callable'
example:
  - 'TypeError: ''str'' object is not callable'
  - 'TypeError: ''module'' object is not callable. Did you mean: ''datetime.datetime(...)''?'
links: https://docs.python.org/3/library/functions.html
---

## Cause
With `( )` after a name, Python calls a function. Here, the name isn't a function, but a
text, a list or a number. Often a variable has the name of a function, like `str` or
`list`, and has replaced it.

## Fix
1. Look for a variable with the name of a function, and rename it:
   ```python
   str = "hello"   # wrong: now str(5) fails
   text = "hello"  # right
   ```
   In a notebook, the wrong one is still there after that. Delete it with `del str`.
2. For an item of a list or a dictionary, use `[ ]`: `names[0]` and not `names(0)`
3. If a comma is missing in a list, Python sees a call. `[(1, 2) (3, 4)]` must be
   `[(1, 2), (3, 4)]`.
4. A `@property` has no `( )`: `user.name` and not `user.name()`
5. For `'module' object`, use the function or class inside of the module:
   `datetime.datetime(2025, 1, 31)`
6. For `'NoneType' object`, there may be one `( )` too many. `save()()` calls the result
   of `save()`, and that is `None`.
