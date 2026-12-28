---
title: The Vue template uses a name that does not exist
match: 'Property "[^"]+" was accessed during render but is not defined on instance'
example: '[Vue warn]: Property "count" was accessed during render but is not defined on instance.'
links: https://vuejs.org/api/composition-api-setup.html
---

## Cause
The template uses a name that the component doesn't have. It has a typo, it isn't in
`data()`, or `setup()` creates it but doesn't return it.

## Fix
1. Compare the spelling in the template and in the script.
2. In `setup()`, return it: `return { count }`
3. Or use `<script setup>`, where everything declared at the top is available.
4. With the Options API, add it to `data()` or `computed`.
