---
title: Vue's server and browser HTML don't match
match: 'Hydration completed but contains mismatches'
example: 'Hydration completed but contains mismatches.'
links: https://vuejs.org/guide/scaling-up/ssr.html#hydration-mismatch
---

## Cause
With server-side rendering, the HTML from the server is different from what Vue renders
first in the browser. Common reasons are `new Date()`, `Math.random()`, `localStorage` or
`window` used while rendering, or HTML the browser corrects, like a `<div>` in a `<p>`.

## Fix
Render the same thing on both sides first, and change it after the component is mounted:

```js
const time = ref('')
onMounted(() => {
  time.value = new Date().toLocaleTimeString()
})
```

To find the place, run the development build: it warns about each mismatch, with the
element it happened in.
