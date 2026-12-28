---
title: Svelte runes mode does not allow export let
match: 'Cannot use `export let` in runes mode'
example: 'Cannot use `export let` in runes mode — use `$props()` instead'
links: https://svelte.dev/docs/svelte/v5-migration-guide
---

## Cause
The component uses runes such as `$state`, so props must be declared with `$props()`.

## Fix
1. Replace `export let name;` with `let { name } = $props();`
2. Give defaults in the same place: `let { name = 'guest' } = $props();`
3. For the other props: `let { name, ...rest } = $props();`
