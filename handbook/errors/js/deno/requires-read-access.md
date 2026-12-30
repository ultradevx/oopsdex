---
title: Deno doesn't allow this program to read a file
match: 'Requires read access to ["<]'
example:
  - 'error: Uncaught (in promise) NotCapable: Requires read access to "config.json", run again with the --allow-read flag'
  - 'error: Uncaught (in promise) PermissionDenied: Requires read access to "config.json", run again with the --allow-read flag'
links: https://docs.deno.com/runtime/fundamentals/security/
---

## Cause
A program in Deno can't read your files until you allow it. The message has the file or
the folder that it wants to read.

## Fix
1. Allow only this file, or a folder with everything in it:
   - `deno run --allow-read=config.json main.ts`
   - `deno run --allow-read=./data main.ts`
2. The flag must stand before the name of the file with your code. After it, Deno gives
   the flag to your program and still blocks the file.
3. A JSON file that belongs to your code needs no flag if you import it:
   `import config from "./config.json" with { type: "json" };`

`--allow-read` without a path allows all files of your computer, also your passwords and
keys. Don't use it, or `-A`, for code that you don't trust.
