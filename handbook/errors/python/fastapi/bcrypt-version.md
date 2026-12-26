---
title: This passlib version is too old for your bcrypt
match: '\(trapped\) error reading bcrypt version|password cannot be longer than 72 bytes'
example:
  - '(trapped) error reading bcrypt version'
  - 'ValueError: password cannot be longer than 72 bytes, truncate manually if necessary (e.g. my_password[:72])'
links:
  - https://fastapi.tiangolo.com/tutorial/security/oauth2-jwt/
  - https://pypi.org/project/bcrypt/
  - https://pypi.org/project/passlib/
---

## Cause
passlib 1.7.4 is from 2020 and doesn't understand newer versions of `bcrypt`. With bcrypt
4.1 to 4.3 you only see this message, and passwords still work. With bcrypt 5, passlib
stops with "password cannot be longer than 72 bytes", also for a short password.

## Fix
1. See which versions you have: `pip show passlib bcrypt`
2. Update passlib. Version 1.9.6 works with bcrypt 5: `pip install --upgrade passlib`
3. If you can't update it, install a bcrypt that fits: `pip install "bcrypt==4.0.1"`
4. For a new project, use `pwdlib`, as FastAPI's documentation does:
   `pip install "pwdlib[argon2]"`
   ```python
   from pwdlib import PasswordHash

   password_hash = PasswordHash.recommended()
   hashed = password_hash.hash("secret")
   password_hash.verify("secret", hashed)
   ```
   This can't check passwords that you saved with bcrypt. They also need `BcryptHasher`.
5. If you use `bcrypt` without passlib, the password really is too long. Limit its length
   in your form, or use Argon2, which has no such limit.

Write the versions in `requirements.txt`, so the server gets the same ones. Never save
passwords as plain text to get around this error.
