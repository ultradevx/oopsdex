---
title: Flask code runs outside the application context
match: 'Working outside of application context'
example: 'RuntimeError: Working outside of application context.'
links: https://flask.palletsprojects.com/en/stable/appcontext/
---

## Cause
The code uses `current_app`, `g` or the database while no request is running, for example
in a script, a test or a background thread.

## Fix
1. Wrap the code: `with app.app_context():` and indent the lines under it.
2. In a thread, give the thread the app object and open the context inside it.
3. In a command, use `@app.cli.command()`, which opens the context for you.
