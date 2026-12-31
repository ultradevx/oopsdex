---
title: Light gray borders are black now
old: Tailwind CSS 3
new: Tailwind CSS 4
hits:
  - an updated app
  - a new app
links: https://tailwindcss.com/docs/upgrade-guide#default-border-color
---

## What happens
A class like `border` or `divide-y` gives an element a border, but no color. In Tailwind CSS 3, this
border was light gray. In Tailwind CSS 4, it has the color of the text, so next to black text it is
black.

Borders with their own color, like `border-red-500`, are not hit. The official upgrade tool adds
the CSS from the fix below for you. If you update by hand, or copy old HTML into a new project, it is
missing.

## Example
```html
<div class="card border p-4">Your order</div>
```

## Fix
1. Add the old color for all borders to your CSS file:

   ```css
   @layer base {
     *, ::after, ::before, ::backdrop, ::file-selector-button {
       border-color: var(--color-gray-200, currentColor);
     }
   }
   ```

For new HTML, write the color next to the border: `border border-gray-200`

## Why it changed
The makers want fewer colors that you didn't choose. Without Tailwind CSS, a border also has the color
of the text.
