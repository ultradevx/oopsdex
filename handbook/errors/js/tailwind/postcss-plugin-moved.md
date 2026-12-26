---
title: Tailwind CSS 4 needs another package for PostCSS
match: 'trying to use `?tailwindcss`? directly as a PostCSS plugin'
example: 'It looks like you''re trying to use `tailwindcss` directly as a PostCSS plugin. The PostCSS plugin has moved to a separate package'
links:
  - https://tailwindcss.com/docs/upgrade-guide
  - https://tailwindcss.com/docs/installation/using-postcss
---

## Cause
Tailwind CSS 4 is installed, but the project is set up for version 3. The part for PostCSS
(the tool that changes your CSS) is now in its own package, `@tailwindcss/postcss`.

## Fix
1. Install it: `npm install --save-dev @tailwindcss/postcss`
2. Use the new name in `postcss.config.mjs`. You don't need `autoprefixer` any more:
   ```js
   export default {
     plugins: {
       "@tailwindcss/postcss": {},
     },
   };
   ```
3. In your CSS file, replace the three `@tailwind` lines with this one:
   ```css
   @import "tailwindcss";
   ```
4. Version 4 doesn't read `tailwind.config.js` on its own. If you still need it, name it
   in the CSS file: `@config "../tailwind.config.js";`
5. Start the dev server again.

In a project with Vite, you can use the package `@tailwindcss/vite` instead. For a large
project, save your work in Git and run `npx @tailwindcss/upgrade`. It does most steps.
If you want to stay on version 3 for now: `npm install --save-dev tailwindcss@3`
