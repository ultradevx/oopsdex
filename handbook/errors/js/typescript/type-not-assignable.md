---
title: TypeScript expected another type for this value
match: '(TS2322|TS2820|Type error): Type ''.+'' is not assignable to type '''
example:
  - 'src/app.ts(12,3): error TS2322: Type ''string'' is not assignable to type ''number''.'
  - 'src/app.ts(6,5): error TS2322: Type ''string | undefined'' is not assignable to type ''string''.'
links:
  - https://www.typescriptlang.org/docs/handbook/2/everyday-types.html
  - https://www.typescriptlang.org/docs/handbook/2/narrowing.html
---

## Cause
A variable or a property gets a value of another type than it was made for. The first type
in the message is what you give, the second is what is allowed. Very often the value can
also be `undefined` or `null`.

## Fix
1. If the first type has `undefined` or `null` in it, give a default:
   `const name: string = user?.name ?? "guest"`
   Or allow it in the type: `string | undefined`. The code that uses it must then check.
2. If the value has the wrong type, convert it: `const count: number = Number(input)`.
   Text that isn't a number becomes `NaN`, so check with `Number.isNaN(count)`.
3. If the type is wrong and the value is right, change the type.
4. If `string` doesn't fit a type like `"GET" | "POST"`, keep the exact text:
   `const options = { method: "GET" as const }`

Don't write `as any`. It doesn't change the value, it only stops the check. A text in a
`number` variable then fails when the app runs: `count.toFixed is not a function`.
