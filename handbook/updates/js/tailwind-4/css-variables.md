---
title: Colors and sizes from a CSS variable are gone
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
  - '-\[--[\w-]+\]'
unsafe:
  - '<button class="bg-[--brand] px-4">Buy now</button>'
  - '<aside className="w-[--sidebar]">'
  - '<p class="text-[--brand]/50">'
safe:
  - '<button class="bg-(--brand) px-4">Buy now</button>'
  - '<button class="bg-[var(--brand)] px-4">Buy now</button>'
links:
  - https://tailwindcss.com/docs/upgrade-guide#variables-in-arbitrary-values
  - https://tailwindcss.com/docs/styling-with-utility-classes#using-arbitrary-values
---

## What happens
A class takes its value from a CSS variable, like `bg-[--brand]`. Tailwind CSS 3 wrote
`background-color: var(--brand)`. Tailwind CSS 4 forgets the `var()`, and browsers ignore the line. The
button then has no background at all.

The same happens with `w-[--sidebar]`, `text-[--brand]` and other classes with `[--`. The official
upgrade tool changes them for you, but not in code that you copy later.

## Example
```html
<button class="bg-[--brand] px-4">Buy now</button>
```

## Fix
1. Search your project for `[--`, and use round brackets:

   ```html
   <button class="bg-(--brand) px-4">Buy now</button>
   ```

`bg-[var(--brand)]` works too, in both versions.

## Why it changed
CSS got new features, and now it isn't always clear what a name like `--brand` without `var()` means.
So Tailwind CSS has its own way to write it, with round brackets.
