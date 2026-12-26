---
title: Your Python file has the same name as a module
match: '\(consider renaming ''[^'']+'' (since it has the same name as the standard library module|if it has the same name as a library you intended to import)'
example:
  - 'AttributeError: module ''random'' has no attribute ''randint'' (consider renaming ''/app/random.py'' since it has the same name as the standard library module named ''random'' and prevents importing that standard library module)'
  - 'ImportError: cannot import name ''randint'' from ''random'' (consider renaming ''/app/random.py'' since it has the same name as the standard library module named ''random'' and prevents importing that standard library module)'
  - 'AttributeError: module ''requests'' has no attribute ''get'' (consider renaming ''/app/requests.py'' if it has the same name as a library you intended to import)'
  - 'ImportError: cannot import name ''BaseModel'' from ''pydantic'' (consider renaming ''/app/pydantic.py'' if it has the same name as a library you intended to import)'
links: https://docs.python.org/3/tutorial/modules.html#the-module-search-path
---

## Cause
Python looks for modules in the folder of your script first. One of your files has the
same name as a module, like `random.py`, so Python imports your file instead of the real
module, and your file doesn't have what you use. Python 3.13 and newer name the file.

## Fix
1. Rename the file from the message to a name that no module has, like `random.py` to
   `dice.py`, and change the imports of it.
2. Run it again. If the message names another file, rename that one too.
3. Python 3.12 and older say "most likely due to a circular import" for the same mistake.
