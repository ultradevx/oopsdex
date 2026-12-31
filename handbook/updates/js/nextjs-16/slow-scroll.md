---
title: A new page scrolls up slowly instead of starting at the top
old: Next.js 15
new: Next.js 16
hits:
  - an updated app
  - an updated app with the new config files
  - a new app
files:
  - '*.css'
  - '*.scss'
  - 'layout.js'
  - 'layout.jsx'
  - 'layout.tsx'
match:
  - 'scroll-behavior:\s*smooth'
  - '["''`\s]scroll-smooth["''`\s]'
except: 'data-scroll-behavior'
unsafe:
  - 'html { scroll-behavior: smooth; }'
  - '<html lang="en" className="scroll-smooth">'
safe:
  - '<html lang="en" className="scroll-smooth" data-scroll-behavior="smooth">'
  - 'scroll-behavior: auto;'
fixed-in:
  - 'layout.js'
  - 'layout.jsx'
  - 'layout.tsx'
fixed: 'data-scroll-behavior='
fixed-line: '<html lang="en" data-scroll-behavior="smooth">'
links:
  - https://nextjs.org/docs/app/guides/upgrading/version-16#scroll-behavior-override
  - https://nextjs.org/docs/messages/missing-data-scroll-behavior
---

## What happens
Your CSS has `scroll-behavior: smooth`, so that a link to a part of the same page scrolls there slowly.
Somebody is far down on a page and clicks a link to another page. In Next.js 15, the new page was at
the top right away. In Next.js 16, it starts far below and scrolls up, so people first see the wrong
part of it.

The official upgrade tool doesn't change this.

## Example
```css
html {
  scroll-behavior: smooth;
}
```

## Fix
1. Add `data-scroll-behavior="smooth"` to `<html>` in `app/layout.js`:

   ```jsx
   <html lang="en" data-scroll-behavior="smooth">
   ```

Links to a part of the same page still scroll slowly.

## Why it changed
Next.js turned the slow scrolling off and on again for each new page. That cost time at the start of
every page, also in apps that don't need it.
