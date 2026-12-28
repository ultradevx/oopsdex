---
title: Uvicorn can't import your app's file
match: 'Error loading ASGI app\. Could not import module'
example: 'ERROR:    Error loading ASGI app. Could not import module "main".'
links: https://uvicorn.dev/settings/
---

## Cause
The text before the `:` in `uvicorn main:app` is a module name. No such module is
found from the folder where you started the command.

## Fix
1. Start Uvicorn in the folder that has `main.py`: `uvicorn main:app`
2. If the file is in a folder, use dots: `uvicorn app.main:app`
3. Or name the folder: `uvicorn main:app --app-dir app`
4. Leave out `.py`. Write `main:app`, not `main.py:app`.
