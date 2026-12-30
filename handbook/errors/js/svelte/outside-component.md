---
title: A Svelte function is called outside a component
match: 'Function called outside component initialization|lifecycle_outside_component'
example: 'Error: Function called outside component initialization'
links:
  - https://svelte.dev/docs/svelte/context
  - https://svelte.dev/docs/svelte/lifecycle-hooks
---

## Cause
`setContext`, `getContext` or a lifecycle function such as `onMount` ran at a time when no
component was being created, for example in a click handler, after `await`, or at the top
of a normal `.js` file.

## Fix
Call it directly in the component's `<script>`, and use the result later:

```svelte
<script>
  import { getContext } from 'svelte';
  const user = getContext('user'); // here, not inside save()

  function save() {
    console.log(user);
  }
</script>
```

A helper function may call it too, as long as the helper itself is called from `<script>`.
