---
title: Light gray borders are black now
old: Tailwind CSS 3
new: Tailwind CSS 4
hits:
  - an updated app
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
  - 'class.*["''`\s](border(-[trblxyse])?(-[1-9])?|divide-[xy](-[1-9])?)["''`\s]'
except:
  - '["''`\s](border|divide)-([trblxyse]-)?(\[|\(|[afgijkmpquvwz]|[bcdehlnorstxy][a-z]+-\d{2,3}\b|c[^o]|d[^ao]|h[^i]|n[^o]|o[^p]|s[^oep\s-]|sec|[belrty][a-z])'
unsafe:
  - '<div class="card border p-4">Your order</div>'
  - '<ul className="divide-y">'
  - '<td class=''border-b px-2''>'
  - '<div class="border hover:border-red-500">'
  - '<div class="border border-dashed p-2">'
safe:
  - '<div class="card border border-gray-200 p-4">Your order</div>'
  - '<ul className="divide-y divide-slate-100">'
  - '<div class="border border-input">'
  - '<li class="border-b border-hairline px-4">'
  - '<td class="border-b border-k-fg-10">'
  - '<img class="border-0">'
  - '<p>Every border is black</p>'
fixed-in:
  - '*.css'
fixed:
  - 'border-color:\s*var\(--color-gray-200'
fixed-line: 'border-color: var(--color-gray-200, currentColor);'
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
