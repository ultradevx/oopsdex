---
title: Photos are less sharp than your code says
old: Next.js 15
new: Next.js 16
hits:
  - an updated app
  - an updated app with the new config files
  - a new app
files:
  - '*.js'
  - '*.jsx'
  - '*.tsx'
match: '\bquality=(\{|")\d+'
except: '\bquality=(\{|")75\b'
unsafe:
  - '<Image src="/shoes.jpg" alt="Red shoes" width={600} height={400} quality={100} />'
  - 'quality="90"'
safe:
  - '<Image src="/shoes.jpg" alt="Red shoes" width={600} height={400} />'
  - '<Image src="/shoes.jpg" alt="Red shoes" quality={75} />'
fixed-in: 'next.config.*'
fixed: '\bqualities\s*:'
fixed-line: 'qualities: [75, 100],'
links:
  - https://nextjs.org/docs/app/guides/upgrading/version-16#qualities-default-breaking-change
  - https://nextjs.org/docs/app/api-reference/components/image#qualities
---

## What happens
You show a photo with `quality={100}`, for example in a portfolio or a shop. Next.js 16 only allows the
quality 75, and takes the nearest allowed one. So the photo comes with 75, and the build and the server
say nothing about it. The same happens with a lower quality: `quality={50}` gives bigger files than
before.

The official upgrade tool doesn't change this. Photos without `quality` are not hit, they always had 75.

## Example
```jsx
<Image src="/shoes.jpg" alt="Red shoes" width={600} height={400} quality={100} />
```

## Fix
1. Write every quality that you use in `next.config.mjs`:

   ```js
   export default {
     images: {
       qualities: [75, 100],
     },
   }
   ```

## Why it changed
Everybody could ask your server for a photo in 100 qualities, and the server had to make and save each
of them. Now it only makes the ones in your list.
