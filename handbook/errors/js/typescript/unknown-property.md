---
title: TypeScript doesn't know this option in the object
match: 'Object literal may only specify known properties'
example:
  - 'next.config.ts(4,3): error TS2353: Object literal may only specify known properties, and ''colour'' does not exist in type ''Options''.'
  - 'src/app.ts(10,22): error TS2561: Object literal may only specify known properties, but ''colour'' does not exist in type ''Options''. Did you mean to write ''color''?'
links: https://www.typescriptlang.org/docs/handbook/2/objects.html#excess-property-checks
---

## Cause
The object has a property that its type doesn't have. It's a typo, it's in the wrong
place, or it's a setting that a newer version of the package has removed or renamed.

## Fix
1. Check the spelling. TypeScript often says "Did you mean" with the right name.
2. See which names are allowed: put the cursor inside the `{ }` in your editor and press
   Ctrl+Space.
3. If it worked before an update, search for the name in the changelog or the upgrade
   guide of the package. The setting may have a new name, or you can delete it.
4. Check the place. Some settings belong one level deeper, inside another object.
5. If it's your own type and the property is right, add it: `colour?: string`

Don't hide it with `as Options`, and don't put the object in a variable first. Both stop
the error, but the package still doesn't know the setting and normally just ignores it.
