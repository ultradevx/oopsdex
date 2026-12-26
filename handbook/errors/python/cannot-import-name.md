---
title: This Python module doesn't have the name that you import
match: 'ImportError: cannot import name ''[^'']+'' from ''[^'']+''(?:$|[^ ]| [^(]| \([^c]| \(c[^o])'
example:
  - 'ImportError: cannot import name ''Mapping'' from ''collections'' (/usr/lib/python3.12/collections/__init__.py)'
  - 'ImportError: cannot import name ''Markup'' from ''flask'' (/app/.venv/lib/python3.12/site-packages/flask/__init__.py)'
links:
  - https://docs.python.org/3/library/exceptions.html#ImportError
  - https://docs.python.org/3/whatsnew/3.10.html#removed
---

## Cause
Python found the module, but this name isn't in it. Often a new version of a package has
moved or removed it, or Python read another file than you think. The path in brackets is
the file that it really read.

## Fix
1. Read this path. If it's a file of your own project, there are two possible reasons:
   - It has the same name as a package, like `random.py`. Rename your file.
   - Two of your files import each other. Move what both need into a third file.
2. If the path is right, compare the name letter by letter, also the capital letters.
3. The name may be in another place now. Two common ones:
   ```python
   from collections.abc import Mapping  # not from collections, since Python 3.10
   from markupsafe import Markup        # not from flask, since Flask 3
   ```
4. For other packages, look at your version with `pip show flask`, and search for the
   name in the list of changes of the package.
5. If the line is in a package that isn't yours, that package is too old for the other
   one. Update it: `pip install --upgrade <package>`
