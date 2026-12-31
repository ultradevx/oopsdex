---
title: npm can't find the program that a script starts
match: '(^sh: (\d+: |line \d+: )?(vite|next|tsc|nodemon|react-scripts|jest|eslint|ng): (command )?not found|^''(vite|next|tsc|nodemon|react-scripts|jest|eslint|ng)'' is not recognized as an internal or external command)'
example:
  - 'sh: 1: vite: not found'
  - '''vite'' is not recognized as an internal or external command,'
  - 'sh: line 1: next: command not found'
links: https://docs.npmjs.com/cli/commands/npm-install
---

## Cause
The script in `package.json` starts a program of the project, such as `vite`, but it isn't
in `node_modules`. Most often the packages were never installed, for example right after
`git clone`.

## Fix
1. Install the packages in the folder with `package.json`, then run the script again:
   `npm install`
2. If it's still missing, see if the program is listed in `package.json`: `npm ls vite`
3. If it isn't listed, add your program: `npm install --save-dev vite`
4. On a server or in CI, `npm install --omit=dev` and `NODE_ENV=production` leave out the
   tools for building. Install all packages before you build.
5. If `node_modules` came from another computer or system, delete that folder and run
   `npm install` again.
