---
title: Tailwind 4 has no init command
match: 'npm (error|ERR!) could not determine executable to run'
example:
  - 'npm error could not determine executable to run'
links:
  - https://tailwindcss.com/docs/installation/using-vite
  - https://tailwindcss.com/docs/upgrade-guide
---

## Cause
`npx` found no program to start in the package. With `npx tailwindcss init`, it's because
Tailwind 4 has no `init` command and needs no `tailwind.config.js`.

## Fix
1. For Tailwind 4 with Vite, install the plugin, add `tailwindcss()` to the plugins in
   `vite.config.js`, and put `@import "tailwindcss";` into your CSS file:
   `npm install tailwindcss @tailwindcss/vite`
2. Without Vite, build the CSS with the command line tool:
   `npm install tailwindcss @tailwindcss/cli`, then
   `npx @tailwindcss/cli -i ./src/input.css -o ./src/output.css`
3. If your guide is for Tailwind 3, install that version:
   `npm install -D tailwindcss@3 postcss autoprefixer`, then `npx tailwindcss init -p`
4. With another package than Tailwind, look at which commands it has in its `bin` folder.
