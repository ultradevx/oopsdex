---
title: A value marked with ! was null
match: 'Null check operator used on a null value'
example: 'Null check operator used on a null value'
links: https://dart.dev/null-safety/understanding-null-safety
---

## Cause
The `!` after a value says that it is never null, but this time it was.

## Fix
1. Find the first line of your own code in the stack trace.
2. Use `?.` to skip the call when the value is null: `user.name?.length`
3. Or give a default: `user.name ?? ''`
4. Or check first:
   `final name = user.name; if (name != null) print(name.length);`
