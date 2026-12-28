---
title: Vue cannot find the value you inject
match: 'injection "[^"\n]+" not found'
example: '[Vue warn]: injection "theme" not found.'
links: https://vuejs.org/guide/components/provide-inject.html
---

## Cause
`inject()` found no `provide()` with that key in any parent component. The provider is
missing, sits lower in the tree, or uses another key.

## Fix
1. Call `provide('theme', value)` in a parent of this component, or `app.provide(...)`.
2. Check that both sides use exactly the same key.
3. Give a default when a missing value is fine: `inject('theme', 'light')`
