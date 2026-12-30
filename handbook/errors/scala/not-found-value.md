---
title: Scala doesn't know this name
match:
  - '(?:error: |\.scala:\d+:(?:\d+:)? ?)not found: (?:value|type|object) \S'
  - '\[E006\] Not Found Error: '
example:
  - 'Main.scala:6: error: not found: value lenght'
  - '[error] /app/src/main/scala/Main.scala:3:17: not found: value ListBuffer'
  - '-- [E006] Not Found Error: Main.scala:6:12 --------------------------------------'
links:
  - https://docs.scala-lang.org/tour/packages-and-imports.html
  - https://www.scala-sbt.org/1.x/docs/Library-Dependencies.html
---

## Cause
Your code uses this name, but at this place Scala can't find it. It has a typo, its
`import` is missing, or it was made inside other brackets. Scala 3 writes the name in the
lines below the error.

## Fix
1. Check the spelling. `total` and `Total` are two different names.
2. If it's a class like `ListBuffer`, import it at the top of the file:
   `import scala.collection.mutable.ListBuffer`
3. A `val` made inside `{ }`, like those of an `if`, only exists there. Let the `if` give
   the value back:
   ```scala
   val total = if (items.isEmpty) 0 else 5
   println(total)
   ```
4. If the line is an `import` and the name is a library, like `cats`, the library is
   missing. Add it to `libraryDependencies` in `build.sbt`, and reload sbt with `reload`.
