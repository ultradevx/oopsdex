---
title: Gradle is too old for this Java
match: '(?:^\s*(?:> )?|_BuildScript_. |General error during [a-z ]+: )Unsupported class file major version \d+'
example:
  - '> BUG! exception in phase ''semantic analysis'' in source unit ''_BuildScript_'' Unsupported class file major version 65'
  - 'Unsupported class file major version 65'
links:
  - https://docs.gradle.org/current/userguide/compatibility.html
  - https://docs.gradle.org/current/userguide/gradle_wrapper.html
---

## Cause
Gradle runs with a Java that is newer than this Gradle knows. Take 44 away from the number
to get the version of Java: 61 is Java 17, 65 is Java 21, and 69 is Java 25.

## Fix
1. Best: use a newer Gradle. Java 17 needs Gradle 7.3 or newer, Java 21 needs 8.5, and
   Java 25 needs 9.1. The first link has the full list. Change the version by hand in
   `gradle/wrapper/gradle-wrapper.properties`, here for Java 21:
   `distributionUrl=https\://services.gradle.org/distributions/gradle-8.14.3-bin.zip`
   The command `./gradlew wrapper` can't do it now, because it fails with the same error.
2. Or start Gradle with an older Java. See what it uses with `./gradlew --version`, and
   let `JAVA_HOME` point to the older one:
   `JAVA_HOME=/path/to/jdk-17 ./gradlew build`
3. In Android Studio and IntelliJ, this is the setting "Gradle JDK". Look in the settings
   for Build Tools, and then Gradle.

A new Gradle can need newer plugins too, like the one for Android. Update them together.
