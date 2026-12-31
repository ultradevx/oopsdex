---
title: Deno can't find a file with code
match:
  - 'Module not found "(?:file|https?)://'
  - 'TS2307 \[ERROR\]: Cannot find module ''(?:file|https?)://'
example:
  - 'error: Module not found "file:///app/utils". Maybe add a ''.ts'' extension or run with --sloppy-imports'
  - 'error: Module not found "file:///app/utils.ts".'
  - 'TS2307 [ERROR]: Cannot find module ''file:///app/utils''. Maybe add a ''.ts'' extension or run with --sloppy-imports'
links: https://docs.deno.com/runtime/fundamentals/modules/
---

## Cause
There is no file at the address in the message. Deno needs the full name with its ending,
and it doesn't guess. The next line says which import it is, if it's not the file that
you wanted to run.

## Fix
1. Write the ending: `import { add } from "./utils.ts";`, and not `"./utils"`.
   It's the ending of the real file. For `utils.ts`, don't write `./utils.js`.
2. Check the path. It starts at the folder of the file with the `import`. The file that
   you run is searched in the folder where you are.
3. Check capital letters. On Linux, `Utils.ts` and `utils.ts` are two different files.
4. If the address starts with `https://`, open it in a browser. Often the name or the
   version in it is wrong.
5. If many old imports have no ending, `--sloppy-imports` lets Deno search for the file:
   `deno run --sloppy-imports main.ts`
   Older versions call it `--unstable-sloppy-imports`. `deno compile` doesn't support it,
   so change the imports when you can.
