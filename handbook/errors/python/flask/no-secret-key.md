---
title: Flask has no secret key for sessions
match: 'The session is unavailable because no secret key was set'
example: 'RuntimeError: The session is unavailable because no secret key was set.'
links: https://flask.palletsprojects.com/en/stable/quickstart/#sessions
---

## Cause
`session` and `flash` sign the cookie with `app.secret_key`, and the app doesn't have one.

## Fix
1. Make a random key: `python -c "import secrets; print(secrets.token_hex())"`
2. Put it in an environment variable, not in your code.
3. Read it when the app starts: `app.secret_key = os.environ["SECRET_KEY"]`
