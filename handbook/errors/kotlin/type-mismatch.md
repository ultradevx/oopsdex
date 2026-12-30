---
title: Kotlin wants another type here
match:
  - '[Aa]rgument type mismatch: actual type is '
  - '[Ii]nitializer type mismatch: expected '
  - '[Tt]ype mismatch: inferred type is '
example:
  - 'Argument type mismatch: actual type is ''String?'', but ''String'' was expected.'
  - 'Initializer type mismatch: expected ''String'', actual ''String?''.'
  - 'Type mismatch: inferred type is String? but String was expected'
links:
  - https://kotlinlang.org/docs/null-safety.html
  - https://kotlinlang.org/docs/numbers.html#type-conversion
---

## Cause
The value has another type than this place needs. The message has both. If the only
difference is a `?`, the value can be `null`, and this place doesn't allow it.

## Fix
1. For `String?` and `String`, decide what happens when it is empty:
   - Use something else: `show(name ?: "Unknown")`
   - Do it only if it's there: `name?.let { show(it) }`
   - Or stop early: `if (name == null) return`
     After this line, Kotlin knows that it isn't `null`.
2. For different types, change the value: `age.toString()`, `text.toIntOrNull()` or
   `number.toLong()`. Kotlin doesn't do this by itself, not even from `Int` to `Long`.
3. If it says `Unit`, the function gives nothing back. Add `return` and the type:
   `fun total(): Int { return 5 }`
4. If the place should really allow `null`, add the `?` there: `fun show(name: String?)`

Don't just write `name!!`. The message is gone, but the app crashes as soon as the value
is `null`.
