---
title: Pages show nothing instead of the value from the address
old: Next.js 15
new: Next.js 16
hits:
  - an updated app
  - a new app
files:
  - 'page.js'
  - 'page.jsx'
  - 'page.tsx'
  - 'layout.js'
  - 'layout.jsx'
  - 'layout.tsx'
  - 'route.js'
  - 'route.ts'
match:
  - '(^|[^.\w])(params|searchParams)\.\w+'
except:
  - 'await |use\('
  - 'searchParams\.(get|getAll|has|set|append|delete|toString|entries|keys|values|forEach|size)\b'
unsafe:
  - 'return <h1>Product: {params.slug}</h1>'
  - 'const product = getProduct(params.slug)'
  - '<h1>Results for: {searchParams.q}</h1>'
safe:
  - 'const { slug } = await params'
  - 'const query = searchParams.get(''q'')'
  - 'const slug = (await params).slug'
fixed-in:
  - 'page.js'
  - 'page.jsx'
  - 'page.tsx'
  - 'layout.js'
  - 'layout.jsx'
  - 'layout.tsx'
  - 'route.js'
  - 'route.ts'
fixed:
  - 'await (\w+\.)?(params|searchParams)\b'
fixed-line: 'const { slug } = await params'
links:
  - https://nextjs.org/docs/app/guides/upgrading/version-16#async-request-apis-breaking-change
  - https://nextjs.org/docs/messages/sync-dynamic-apis
---

## What happens
A page reads `params.slug` or `searchParams.q`. In Next.js 15, this still worked, with a warning only
in `next dev`. In Next.js 16, the value is `undefined`, and React shows nothing for it. So the page of
every product has no name, and the search shows no word. The status is 200, and the build and the
server show no error.

This happens in JavaScript projects. The official upgrade tool changes your pages, but only with its
part `next-async-request-api`, which you start yourself.

## Example
```jsx
export default function Page({ params }) {
  return <h1>Product: {params.slug}</h1>
}
```

## Fix
1. Make the page `async`, and wait for the values:

   ```jsx
   export default async function Page({ params }) {
     const { slug } = await params

     return <h1>Product: {slug}</h1>
   }
   ```

If you have many pages, let the official tool do it: `npx @next/codemod@latest next-async-request-api .`

## Why it changed
Next.js can prepare the parts of a page that don't need the address before somebody opens it. For that,
the values must come later, so they are a promise. Next.js 15 allowed the old way only for a while.
