---
title: A Vue component tries to change its own prop
match: 'Set operation on key "[^"\n]+" failed: target is readonly'
example: '[Vue warn]: Set operation on key "title" failed: target is readonly.'
links: https://vuejs.org/guide/components/props.html#one-way-data-flow
---

## Cause
The component assigns to a prop. Props belong to the parent, so Vue keeps them read-only.

## Fix
1. To change it for the parent too, emit an event and let the parent change the value.
2. For a two-way value, use `defineModel()` (Vue 3.4 and newer).
3. To change only a local copy: `const title = ref(props.title)`
