---
title: pip installed a version that another package doesn't want
match: 'pip''s dependency resolver does not currently take into account'
example: 'ERROR: pip''s dependency resolver does not currently take into account all the packages that are installed. This behaviour is the source of the following dependency conflicts.'
links:
  - https://pip.pypa.io/en/stable/topics/dependency-resolution/
  - https://pip.pypa.io/en/stable/cli/pip_check/
---

## Cause
The new package is installed, but it changed a package that another one needs in a
different version. The lines below name them, for example: "requests 2.31.0 requires
urllib3<3,>=1.21.1, but you have urllib3 1.20". Here, `requests` may stop working.

## Fix
1. Read the lines below. The first name is the package that now has a problem.
2. If you don't need that package in this project, make a fresh virtual environment. It
   has only the packages of this project:
   ```sh
   python -m venv .venv
   ```
   Turn it on with `source .venv/bin/activate`, or `.venv\Scripts\activate` on Windows.
   Then run `pip install -r requirements.txt`.
3. If you need both, give pip both names in one command. It then looks for versions that
   fit together: `pip install --upgrade requests urllib3`
4. If pip finds none, one of them is too old. Allow a newer version in `requirements.txt`.
5. Check the result. `pip check` should say "No broken requirements found."

Don't ignore this because "Successfully installed" comes after it. The other package can
fail later, with an error that says nothing about the versions.
