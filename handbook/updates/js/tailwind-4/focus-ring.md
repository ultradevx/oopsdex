---
title: The ring around a field is thin and black
old: Tailwind CSS 3
new: Tailwind CSS 4
hits:
  - an updated app
  - an updated app with the new config files
  - a new app
files:
  - '*.html'
  - '*.jsx'
  - '*.tsx'
  - '*.vue'
  - '*.svelte'
  - '*.astro'
  - '*.php'
  - '*.erb'
match:
  - 'class.*["''`\s:]ring["''`\s]'
unsafe:
  - '<input class="focus:outline-none focus:ring" placeholder="Your email address">'
  - '<input className="ring px-2" />'
safe:
  - '<input class="focus:ring-3 focus:ring-blue-500">'
  - '<p class="big">The phones rings</p>'
  - '<a class="ring-2 ring-red-500">'
fixed-in:
  - '*.css'
fixed:
  - '--default-ring-color\s*:'
fixed-line: '--default-ring-color: rgb(59 130 246 / 0.5);'
links:
  - https://tailwindcss.com/docs/upgrade-guide#default-ring-width-and-color
  - https://tailwindcss.com/docs/box-shadow#adding-a-ring
---

## What happens
Many forms show with `focus:ring` which field you are in. In Tailwind CSS 3, this ring was blue and 3
pixels wide. In Tailwind CSS 4, it is only 1 pixel wide and has the color of the text. So it is much
harder to see where you are, above all for people who use only the keyboard.

The official upgrade tool repairs half of it. It writes `focus:ring-3`, so the ring is wide again, but
its color is still the one of the text.

Rings with their own width and color, like `ring-2 ring-red-500`, are not hit.

## Example
```html
<input class="focus:outline-none focus:ring" placeholder="Your email address">
```

## Fix
1. Add the old width and the old color to your CSS file:

   ```css
   @theme {
     --default-ring-width: 3px;
     --default-ring-color: rgb(59 130 246 / 0.5);
   }
   ```

For new HTML, write both in the class: `focus:ring-3 focus:ring-blue-500`

## Why it changed
Borders, outlines and rings now work the same: 1 pixel wide, in the color of the text.
