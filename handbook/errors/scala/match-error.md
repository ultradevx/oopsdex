---
title: A Scala match has no case for this value
match: 'scala\.MatchError: '
example:
  - 'Exception in thread "main" scala.MatchError: 5 (of class java.lang.Integer)'
  - 'Exception in thread "main" scala.MatchError: Cancelled (of class Cancelled$)'
links:
  - https://docs.scala-lang.org/tour/pattern-matching.html
  - https://www.scala-lang.org/api/current/scala/MatchError.html
---

## Cause
A `match` got a value, and none of its `case` lines fits. The message has the value and
its type. The first line below it has the file and the line of the `match`.

## Fix
1. Add the missing `case`, or one for all other values at the end:
   ```scala
   def day(n: Int): String = n match {
     case 1 => "Monday"
     case 2 => "Tuesday"
     case other => s"unknown day: $other"
   }
   ```
2. If the values are your own types, put `sealed` in front of their `trait`. Then the
   compiler warns you: `match may not be exhaustive`. Add each case that it names.
   With `sealed`, a `case _` hides this warning, also for types that you add later.
3. It can also come from a line like `val Array(a, b) = text.split(",")`. It fails if
   there aren't exactly two parts. Use a `match` with a `case _` for the rest:
   ```scala
   text.split(",") match {
     case Array(a, b) => println(a + b)
     case _ => println("I need two values")
   }
   ```
