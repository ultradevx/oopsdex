---
title: This Python module doesn't have what you use from it
match: 'AttributeError: module ''[^'']+'' has no attribute ''[^'']+''(?:$|[^ ]| [^(]| \([^c]| \(c[^o])'
example:
  - 'AttributeError: module ''random'' has no attribute ''randint'''
  - 'AttributeError: module ''numpy'' has no attribute ''float''.'
links:
  - https://docs.python.org/3/tutorial/modules.html#the-module-search-path
  - https://numpy.org/doc/stable/release/1.20.0-notes.html#deprecations
---

## Cause
The module is there, but this name isn't in it. Very often, your own file has the name
of the module, like `random.py`, and Python reads that one. Or a new version has removed
the name.

## Fix
1. See which file Python reads: `python -c "import random; print(random.__file__)"`
   Run it in the folder of your script. If it shows your own file, rename that file.
2. `datetime` is a module with a class of the same name in it. Use one of these:
   ```python
   from datetime import datetime
   print(datetime.now())
   ```
   ```python
   import datetime
   print(datetime.datetime.now())
   ```
3. NumPy has removed `np.float`, `np.int` and `np.object`. Use `float`, `int` and
   `object`. Python itself has removed `time.clock()`. Use `time.perf_counter()`.
4. If the name is a module inside of a package, import it with its full name:
   `import xml.dom.minidom`
5. Otherwise, compare the name letter by letter. This shows all names of the module:
   `print(dir(random))`
