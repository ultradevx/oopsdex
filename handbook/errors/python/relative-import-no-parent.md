---
title: Python doesn't know the parent package of a relative import
match: 'attempted relative import with no known parent package'
example: 'ImportError: attempted relative import with no known parent package'
links: https://docs.python.org/3/tutorial/modules.html#intra-package-references
---

## Cause
A file uses a relative import with a dot, like `from .cart import total`, and was
started directly with `python shop/main.py`. Python then runs it as a top-level
script, so it doesn't know that `shop` is a package.

## Fix
1. Go to the folder above the package and run it as a module with `-m` (no `.py`):
   `python -m shop.main`
2. For a small standalone script, drop the leading dot:
   `from cart import total`
3. Make sure the package folder has an `__init__.py` file if your Python version or
   tools expect an explicit package.
