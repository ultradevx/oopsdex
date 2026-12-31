---
title: Buttons that show up on hover are invisible on phones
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
  - '["''`\s](opacity-0|invisible|hidden)["''`\s].*hover(/[\w-]+)?:(opacity-100|visible|block|flex|grid|inline)'
  - 'hover(/[\w-]+)?:(opacity-100|visible|block|flex|grid|inline).*["''`\s](opacity-0|invisible|hidden)["''`\s]'
except:
  - 'pointer-(coarse|fine):|no-hover:'
unsafe:
  - 'Holiday.jpg <button class="opacity-0 group-hover:opacity-100">Delete</button>'
  - '<ul className="hidden group-hover/menu:block">'
  - '<span class="group-hover:visible invisible">'
safe:
  - '<button class="pointer-fine:opacity-0 pointer-fine:group-hover:opacity-100">Delete</button>'
  - '<a class="opacity-70 hover:opacity-100">'
  - '<a class="overflow-hidden hover:bg-red-500">'
fixed-in:
  - '*.css'
fixed:
  - '@custom-variant\s+hover\b'
fixed-line: '@custom-variant hover (&:hover);'
links:
  - https://tailwindcss.com/docs/upgrade-guide#hover-styles-on-mobile
  - https://tailwindcss.com/docs/hover-focus-and-other-states
---

## What happens
A button is invisible until the mouse is over its card, with `group-hover:opacity-100`. A phone has no
mouse, but in Tailwind CSS 3 a tap on the card also showed the button. In Tailwind CSS 4, `hover:` and
`group-hover:` do nothing on a phone, so nobody there can see the button. On your computer, everything
looks right.

The official upgrade tool doesn't change this. It doesn't hit you if `hover:` only changes a color or
something else that people don't need.

## Example
```html
<div class="card group p-4">
  Holiday.jpg <button class="opacity-0 group-hover:opacity-100">Delete</button>
</div>
```

## Fix
1. Bring the old `hover` back, with this line in your CSS file:

   ```css
   @custom-variant hover (&:hover);
   ```

It is better if nobody needs to tap first to find a button. Then hide it only on devices with a mouse,
and it is always there on a phone: `pointer-fine:opacity-0 pointer-fine:group-hover:opacity-100`

## Why it changed
On a phone, the hover style stays after a tap, until you tap on something else. The makers say that
hover should only be an extra, and that a page must also work without it.
