---
title: Scala wants another type here
match:
  - '(?:^\s*|error: |\.scala:\d+:(?:\d+:)? ?)type mismatch;\s*(?:$|found\s*:)'
  - '\[E007\] Type Mismatch Error: '
example:
  - 'Main.scala:6: error: type mismatch;'
  - '[error] /app/src/main/scala/Main.scala:6:18: type mismatch;'
  - '-- [E007] Type Mismatch Error: Main.scala:6:17 ----------------------------------'
links:
  - https://docs.scala-lang.org/tour/unified-types.html
  - https://docs.scala-lang.org/scala3/book/fp-functional-error-handling.html
---

## Cause
The value has another type than this place needs. The lines below the error have both:
`found` is what you gave, and `required` is what Scala wants.

## Fix
1. Text to number: `text.toInt`. This crashes if the text isn't a number. For text from
   people or files, use `text.toIntOption` (Scala 2.13 or newer), which gives an `Option`.
2. Number to text: `n.toString`
3. If it says `found: Option[Int]` and `required: Int`, the value can be missing. Say what
   to use then: `find(id).getOrElse(0)`
4. `Double` to `Int`: `2.5.toInt` gives 2. It cuts off the rest. If you need the rest,
   change the type to `Double`.
5. If it says `found: Unit`, there is often an `if` without `else`. Add the `else`:
   `if (n > 5) true else false`

Don't use `.get` on an `Option` to make the error go away. It crashes if there is no
value.
