---
title: Vite found JSX in a .js file
match: 'Failed to parse source for import analysis'
example: '[vite] Internal server error: Failed to parse source for import analysis because the content contains invalid JS syntax. If you are using JSX, make sure to name the file with the .jsx or .tsx extension.'
links: https://vite.dev/guide/features.html
---

## Cause
Vite reads JSX only in `.jsx` and `.tsx` files. A `.js` file with JSX, or with broken
syntax, can't be read.

## Fix
1. Rename the file to `.jsx` (or `.tsx` for TypeScript) and update the imports.
2. In `index.html`, change the script path too, such as `/src/main.jsx`.
3. If there is no JSX, look for a syntax mistake at the line in the message.
