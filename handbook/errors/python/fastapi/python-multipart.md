---
title: FastAPI needs python-multipart for form data
match: 'Form data requires "python-multipart" to be installed'
example: 'RuntimeError: Form data requires "python-multipart" to be installed.'
links: https://fastapi.tiangolo.com/tutorial/request-forms/
---

## Cause
A route uses `Form()`, `File()` or `UploadFile`. FastAPI needs an extra package to read
that kind of data.

## Fix
1. Install it in the same environment as your app: `pip install python-multipart`
2. Add `python-multipart` to `requirements.txt`, so the server has it too.
