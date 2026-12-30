---
title: Kotlin doesn't know this name
match: '[Uu]nresolved reference(?:: | '')\w'
example:
  - 'e: file:///home/ana/shop/app/src/main/java/MainActivity.kt:14:5 Unresolved reference ''Text''.'
  - 'e: MainActivity.kt: (14, 5): Unresolved reference: Text'
links:
  - https://kotlinlang.org/docs/packages.html#imports
  - https://developer.android.com/build/dependencies
---

## Cause
Your code uses the name in the message, but Kotlin can't find it. The numbers after the
file name are the line and the column.

## Fix
1. Check the spelling. `text` and `Text` are two different names.
2. Most often, the `import` is missing. In Android Studio or IntelliJ, click on the red
   name and press Alt+Enter (Option+Enter on a Mac). If there are several choices, look at
   the package. For Compose, `Text` comes from `androidx.compose.material3`.
3. If the line with `import` is red as well, the library is missing. Add it to
   `dependencies` in the `build.gradle.kts` of the module, and click on "Sync Now".
4. For `R` or `BuildConfig`, there is often another error first, like a mistake in an XML
   file. Fix the first error in the list, and build again.
5. If it says `on receiver of type`, the name before the dot was found, but it has nothing
   with this name. Look at its type.
6. If a variable was made inside `{ }`, it only exists there. Make it before the `{`.
