---
title: Python can't go through this value like a list
match:
  - 'TypeError: ''[^'']+'' object is not iterable'
  - 'TypeError: cannot unpack non-iterable \S+ object'
example:
  - 'TypeError: ''NoneType'' object is not iterable'
  - 'TypeError: ''int'' object is not iterable'
  - 'TypeError: cannot unpack non-iterable NoneType object'
links:
  - https://docs.python.org/3/glossary.html#term-iterable
  - https://docs.python.org/3/howto/sorting.html
---

## Cause
A loop, `list()` or `a, b = ...` needs several values, like a list, but got only one. With
`NoneType`, it got nothing at all: often a function forgot its `return`.

## Fix
1. For `NoneType`, look at the function that gives the value. It needs a `return` in every
   way through it, also when nothing was found: `return []`
2. `sort()`, `append()` and `reverse()` change the list and give back `None`:
   ```python
   for name in names.sort():   # wrong
   for name in sorted(names):  # right
   ```
3. For `int`, you may have forgotten `range`:
   ```python
   for i in len(names):         # wrong
   for i in range(len(names)):  # right
   for name in names:           # even better
   ```
4. For `a, b = load()`, the function must always give back two values. If it can fail,
   look at the result first:
   ```python
   result = load()
   if result is not None:
       a, b = result
   ```
5. For `'builtin_function_or_method'` or `'method'`, the `( )` is missing:
   `user.items()` and not `user.items`
