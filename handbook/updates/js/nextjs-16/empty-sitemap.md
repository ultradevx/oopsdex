---
title: The sitemap has no pages for Google anymore
old: Next.js 15
new: Next.js 16
hits:
  - an updated app
  - an updated app with the new config files
  - a new app
files:
  - 'sitemap.js'
  - 'sitemap.ts'
match: 'sitemap\(\{\s*id\b'
except: 'Promise<'
unsafe:
  - 'export default function sitemap({ id }) {'
  - 'export default async function sitemap({ id }: { id: number }) {'
safe:
  - 'export default async function sitemap({ id }: { id: Promise<string> }) {'
  - 'export default async function sitemap(props) {'
  - 'export default function sitemap() {'
links:
  - https://nextjs.org/docs/app/guides/upgrading/version-16#async-id-parameter-for-sitemap-breaking-change
  - https://nextjs.org/docs/app/api-reference/functions/generate-sitemaps
---

## What happens
A big shop splits its sitemap into several files with `generateSitemaps`. The function `sitemap` gets
the number of the file as `id`. In Next.js 16, `id` is a promise, so `id * 1000` isn't a number
anymore. Each file is still there with the status 200, but it is empty. Google then doesn't learn about
your new pages, and nothing tells you.

The official upgrade tool doesn't change this. An app with only one sitemap, without
`generateSitemaps`, is not hit.

## Example
```js
export default function sitemap({ id }) {
  return products.slice(id * 1000, id * 1000 + 1000).map(name => ({ url: `https://example.com/products/${name}` }))
}
```

## Fix
1. Make the function `async`, and wait for the `id`:

   ```js
   export default async function sitemap(props) {
     const id = await props.id

     return products.slice(id * 1000, id * 1000 + 1000).map(name => ({ url: `https://example.com/products/${name}` }))
   }
   ```

`id` is a text now, like `'0'`. If you add something to it, write `Number(await props.id)`.

## Why it changed
It works like `params` in a page now, which is a promise too.
