---
title: TypeScript doesn't accept this value for the function
match: 'Argument of type ''.+'' is not assignable to parameter of type '''
example:
  - 'src/app.ts(20,15): error TS2345: Argument of type ''string | undefined'' is not assignable to parameter of type ''string''.'
  - 'src/app.ts(9,7): error TS2345: Argument of type ''number'' is not assignable to parameter of type ''string''.'
links: https://www.typescriptlang.org/docs/handbook/2/narrowing.html
---

## Cause
A function gets a value of the wrong type. The most common one is `string | undefined`:
the value can be missing, but the function always needs a text. Every variable from
`process.env` has this type, because nobody knows if it is set.

## Fix
1. If the app can't work without the value, check it first and stop with a clear message:
   ```ts
   const key = process.env.API_KEY;
   if (!key) throw new Error("API_KEY is not set");
   connect(key);
   ```
   After the check, TypeScript knows that `key` is a `string`.
2. If there is a good default, use it: `connect(process.env.HOST ?? "localhost")`.
   Don't do this for a password or a key.
3. For other types, check that the arguments are in the right order. Then convert the
   value, for example `greet(String(id))`.

Don't write `process.env.API_KEY!` or `as string`. The error goes away, but the function
still gets `undefined` when the variable isn't set.
