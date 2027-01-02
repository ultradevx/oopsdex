---
title: Small shadows, round corners and blurs are bigger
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
  - '["''`\s:](rounded(-[a-z]{1,2})?|(drop-)?shadow|(backdrop-)?blur)-sm["''`\s]'
unsafe:
  - '<button class="rounded-sm px-4 shadow-sm">Save</button>'
  - '<img class="blur-sm" src="photo.jpg" alt="">'
  - '<div className="hover:drop-shadow-sm rounded-tl-sm">'
safe:
  - '<button class="rounded-xs px-4 shadow-xs">Save</button>'
  - '<p class="text-sm max-w-sm rounded shadow">'
fixed-in:
  - '*.html'
  - '*.jsx'
  - '*.tsx'
  - '*.vue'
  - '*.svelte'
  - '*.astro'
  - '*.php'
  - '*.erb'
fixed:
  - '["''`\s:](rounded(-[a-z]{1,2})?|(drop-)?shadow|(backdrop-)?blur)-xs["''`\s]'
fixed-line: '<button class="rounded-xs px-4 shadow-xs">Save</button>'
links: https://tailwindcss.com/docs/upgrade-guide#renamed-utilities
---

## What happens
The names of some sizes moved by one step. `rounded-sm`, `shadow-sm` and `blur-sm` still exist, but
now they mean the next bigger size. The old small size has the new name `xs`:

- `rounded-sm` is now `rounded-xs`
- `shadow-sm` is now `shadow-xs`
- `drop-shadow-sm` is now `drop-shadow-xs`
- `blur-sm` is now `blur-xs`
- `backdrop-blur-sm` is now `backdrop-blur-xs`

The names without a size, like `rounded` and `shadow`, still look the same. The official upgrade tool
changes the names for you. Classes that you copy later from an old project or an old tutorial still
have the old names.

## Example
```html
<button class="rounded-sm px-4 shadow-sm">Save</button>
<img class="blur-sm" src="photo.jpg" alt="">
```

## Fix
1. Replace `-sm` with `-xs` in these classes:

   ```html
   <button class="rounded-xs px-4 shadow-xs">Save</button>
   <img class="blur-xs" src="photo.jpg" alt="">
   ```

Do this only once. If you do it again after you wrote new classes, you change sizes that were right.

## Why it changed
Now every size has a name. Before, the size between `sm` and `md` was only called `rounded` or
`shadow`.
