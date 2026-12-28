---
title: Tailwind doesn't know a class used in @apply
match: 'Cannot apply unknown utility class'
example: 'Cannot apply unknown utility class `bg-brand`'
links: https://tailwindcss.com/docs/functions-and-directives
---

## Cause
`@apply` names a class that Tailwind doesn't have: a typo, or a color that isn't in your
theme.

## Fix
1. Check the spelling of the class in the message.
2. In version 4, add your color to the theme: `@theme { --color-brand: #123456; }`
3. In a Vue, Svelte or CSS module file, add `@reference` to your main CSS file first.
