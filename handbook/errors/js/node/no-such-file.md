---
title: Node.js doesn't find a file or folder
match: '(^|\[|[^:] |[^n]: |[^o]n: |[^s]on: )Error: ENOENT: no such file or directory'
example:
  - 'Error: ENOENT: no such file or directory, open ''./config.json'''
  - '[Error: ENOENT: no such file or directory, scandir ''/app/uploads''] {'
links:
  - https://nodejs.org/api/fs.html#file-paths
  - https://nodejs.org/api/errors.html#common-system-errors
---

## Cause
The path in the message doesn't exist. Often the file is there, but Node.js looks in
another folder: a path like `./config.json` starts at the folder where you ran the
command, and not at the folder of your code.

## Fix
1. Start the path at the folder of your code. In a file with `require`:
   ```js
   const path = require("node:path");
   const file = path.join(__dirname, "config.json");
   ```
   In a file with `import` (Node.js 20.11 or newer, but not 21.0 and 21.1):
   ```js
   import path from "node:path";
   const file = path.join(import.meta.dirname, "config.json");
   ```
2. If you write a new file, its folder must exist. Create it first:
   `fs.mkdirSync("logs", { recursive: true });`
3. If it only fails on the server, check capital letters. Linux needs `Config.json` to be
   written exactly like the file.
4. Also on the server: check that the file is really there. Files from `.gitignore`, like
   `.env`, aren't in Git, and files from `.dockerignore` aren't in the Docker image.
5. On Windows, `\t` and `\n` in a text aren't a folder. Write `"C:/temp/new.txt"`.
