---
title: A changed photo stays the old one for 4 hours
old: Next.js 15
new: Next.js 16
hits:
  - an updated app
  - an updated app with the new config files
  - a new app
files: 'next.config.*'
match: '\bremotePatterns\s*:'
unsafe: 'remotePatterns: [{ protocol: ''https'', hostname: ''cdn.example.com'' }],'
safe: 'qualities: [75, 100],'
fixed-in: 'next.config.*'
fixed: '\bminimumCacheTTL\s*:'
fixed-line: 'minimumCacheTTL: 60,'
links:
  - https://nextjs.org/docs/app/guides/upgrading/version-16#minimumcachettl-default-breaking-change
  - https://nextjs.org/docs/app/api-reference/components/image#minimumcachettl
---

## What happens
Somebody replaces a photo, and the new one has the same address, like the profile picture of a user.
Next.js keeps the smaller copies that it makes with `<Image>`. In Next.js 15, it kept them for at least
1 minute. In Next.js 16, it is 4 hours, and the browser keeps them that long too. So people think that
their upload didn't work.

Photos that get a new address when they change are not hit, and also not the ones that you `import`.
If the server of the photo itself asks for more than 4 hours, nothing changes.

## Example
```jsx
<Image src="/shoes.jpg" alt="Red shoes" width={600} height={400} />
```

## Fix
1. Bring the old time back in `next.config.mjs`. It is in seconds:

   ```js
   export default {
     images: {
       minimumCacheTTL: 60,
     },
   }
   ```

It is better if each new photo gets a new address, like `/avatars/42.jpg?v=2`. Then people see it right
away, and your server has less work.

## Why it changed
Many photos have no time of their own, so the server made the same copies again each minute. That cost
a lot of computing time and money.
