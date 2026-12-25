---
title: npm on Windows can't change a file that is in use
match: 'npm (error|ERR!|warn|WARN) .*(EPERM: operation not permitted|EBUSY: resource busy or locked)'
example:
  - 'npm error Error: EPERM: operation not permitted, unlink ''C:\shop\node_modules\esbuild\esbuild.exe'''
  - 'npm error [Error: EPERM: operation not permitted, unlink ''C:\shop\node_modules\esbuild\esbuild.exe''] {'
  - 'npm error EBUSY: resource busy or locked, copyfile ''C:\shop\node_modules\esbuild\esbuild.exe'''
links: https://docs.npmjs.com/common-errors
---

## Cause
npm wants to delete or replace a file, but another program still uses it. Windows doesn't
allow that. Mostly it's your own dev server, the editor or the virus scanner.

## Fix
1. Stop the dev server with Ctrl+C in its terminal, then try again.
2. If it's closed already, a part of it may still run. This PowerShell command shows the
   programs that were started from a `node_modules` folder:
   ```powershell
   Get-Process | Where-Object Path -like "*node_modules*" | Select-Object Id, Path
   ```
   Close the one from your project: `Stop-Process -Id <Id>`
3. Close the editor too, and try again in a normal terminal.
4. If a file still stays, delete the packages and install them again:
   ```powershell
   Remove-Item -Recurse -Force node_modules
   npm install
   ```
5. If it happens often, check if the project is in a folder that OneDrive or Dropbox
   syncs. Move it to another one, like `C:\code`.

npm suggests to run the command as administrator. That is rarely right: the file is still
in use, and the scripts of all packages would run with full rights. Don't turn off the
virus scanner either.
