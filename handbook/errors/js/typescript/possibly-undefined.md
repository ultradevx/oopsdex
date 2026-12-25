---
title: TypeScript says that a value can be undefined or null
match: 'is possibly ''(undefined|null)'''
example:
  - 'src/index.ts(45,3): error TS2532: Object is possibly ''undefined''.'
  - 'src/index.ts(12,13): error TS18048: ''user'' is possibly ''undefined''.'
  - 'src/index.ts(15,1): error TS2531: Object is possibly ''null''.'
links:
  - https://www.typescriptlang.org/docs/handbook/2/narrowing.html
  - https://www.typescriptlang.org/tsconfig/#strictNullChecks
---

## Cause
The code uses a value that can be missing. For example, `find()` gives `undefined` when
nothing fits, and `document.querySelector()` gives `null`. Without a check, the app would
stop there with "Cannot read properties of undefined".

## Fix
1. Check the value first. After the `if`, TypeScript knows that it exists:
   ```ts
   const user = users.find((u) => u.id === id);
   if (!user) throw new Error("User not found");
   console.log(user.name);
   ```
2. If it may be missing, use `?.` and a default with `??`:
   `const name = user?.name ?? "guest"`
3. If it can never be missing, look at its type. Maybe a `?` or `| undefined` is there
   that isn't needed.

Don't write `user!.name`. The `!` only switches the check off, and the app still stops
when the value is missing. Don't turn off `strict` either, it finds these errors for you.
