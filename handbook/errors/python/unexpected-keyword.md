---
title: Python function doesn't know this argument name
match: '\bgot an unexpected keyword argument '
example: 'TypeError: connect() got an unexpected keyword argument ''timeout'''
links:
  - https://docs.python.org/3/tutorial/controlflow.html#keyword-arguments
---

## Cause
The call passes `name=value`, but the function has no parameter with that name. It has a
typo, or the example you followed is for another version of the package.

## Fix
1. See which names the function takes: `help(connect)`
2. Correct the name, or remove the argument.
3. If it belongs to a package, check the installed version and read the docs for that
   version: `pip show package-name`
4. If it is your own function, add the parameter: `def connect(host, timeout=10):`
