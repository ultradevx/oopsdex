---
title: pip can't find a version of this package for you
match: 'Could not find a version that satisfies the requirement'
example: 'ERROR: Could not find a version that satisfies the requirement tensorflow==1.15 (from versions: none)'
links:
  - https://docs.python.org/3/library/venv.html
  - https://pip.pypa.io/en/stable/cli/pip_install/
---

## Cause
pip found no version that fits your wish and your version of Python. The names in
"from versions" are the ones that would fit. If it says `none`, the package doesn't
support your Python or system, its name is wrong, or pip can't reach the internet.

## Fix
1. If there is a list of versions, choose one of them, or leave the number out:
   `pip install tensorflow`
2. If it says `none`, look for the package on pypi.org. Check the name, and which versions
   of Python it needs ("Requires: Python"). See yours with `python --version`.
3. If your Python is too new or too old, install the right one next to it. Then make a
   virtual environment with it. On Windows:
   ```powershell
   py -3.12 -m venv .venv
   .venv\Scripts\activate
   ```
   On Linux and macOS:
   ```sh
   python3.12 -m venv .venv
   source .venv/bin/activate
   ```
4. If every package fails, check your internet connection. In a company, pip may need
   another server: `pip config list` shows which one is set.
5. An old pip may not understand new packages: `python -m pip install --upgrade pip`

Don't just install a package with a similar name. Some are made to steal passwords, and
they can run code as soon as you install them.
