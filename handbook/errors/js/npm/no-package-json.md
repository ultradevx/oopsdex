---
title: npm can't find package.json in this folder
match: 'npm (error|ERR!) enoent .*no such file or directory, open ''[^'']*package\.json'''
example:
  - 'npm error enoent Could not read package.json: Error: ENOENT: no such file or directory, open ''/home/ana/shop/package.json'''
  - 'npm ERR! enoent ENOENT: no such file or directory, open ''/home/ana/shop/package.json'''
links: https://docs.npmjs.com/cli/commands/npm-init
---

## Cause
npm looks for `package.json` in the folder where you are and in the folders above it, and
there is none. Usually the terminal is one folder too high, for example right after
`git clone`. The path in the error shows where npm looked.

## Fix
1. See what is in the folder: `ls`
2. Go to the folder that has `package.json` and try again:
   ```sh
   cd shop
   npm install
   ```
   In some projects, it's one level deeper, like `shop/frontend`.
3. If you can't see it, search for it with Git: `git ls-files "*package.json"`
4. If this file was there before, get it back: `git restore package.json`
5. Only for a new project, make the file: `npm init -y`

Don't run `npm init` in a project that you downloaded. It makes a new `package.json` in
the wrong folder, and then the next error is "Missing script".
