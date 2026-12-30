---
title: sbt can't find or download a library
match: 'sbt\.(?:librarymanagement\.)?ResolveException: (?:Error downloading|unresolved dependency|download failed)'
example:
  - '[error] (update) sbt.librarymanagement.ResolveException: Error downloading org.typelevel:cats-core_3:2.99.0'
  - '[error] (update) sbt.librarymanagement.ResolveException: unresolved dependency: org.typelevel#cats-core_3;2.99.0: not found'
links:
  - https://www.scala-sbt.org/1.x/docs/Library-Dependencies.html
  - https://www.scala-sbt.org/1.x/docs/Resolvers.html
---

## Cause
There is no library with this name and version in the places where sbt looks, or sbt can't
reach them. The lines below the error show each address that it tried.

## Fix
1. Look for the library on https://central.sonatype.com, and use a version that exists:
   `libraryDependencies += "org.typelevel" %% "cats-core" % "2.13.0"`
2. Look at the end of the name in the error. `%%` adds your Scala version, like `_3` or
   `_2.13`, and `%` adds nothing:
   - A Scala library needs `%%`. If `_3` is missing in the error, you wrote `%`.
   - A Java library needs `%`: `"com.google.code.gson" % "gson" % "2.11.0"`
3. If the version exists, but not for your Scala, use a newer version of the library, or
   change `scalaVersion`.
4. If the library is on another server, add it in `build.sbt`:
   `resolvers += "My company" at "https://repo.example.com/maven"`
5. If the lines say `download error` and not `not found`, sbt couldn't reach the server.
   Check your internet and your proxy, and try again.
