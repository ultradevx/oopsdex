---
title: TypeScript found no form of the function that fits
match: 'error TS2769: No overload matches this call'
example: 'error TS2769: No overload matches this call.'
links: https://www.typescriptlang.org/docs/handbook/2/functions.html#function-overloads
---

## Cause
The function can be called in several ways, and your arguments fit none of them.

## Fix
1. Read the lines under the message: they say which argument doesn't fit.
2. Change that argument to the expected type, such as `String(value)`.
3. Hover over the function in your editor to see all the ways to call it.
4. Check for a value that can be `undefined`, and handle that case first.
