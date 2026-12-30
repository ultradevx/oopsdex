---
title: The Gradle project needs a newer Java than the one that builds it
match: '(?:^|[^:] )error: (?:invalid (?:source|target) release: \d+|release version [1-9]\d not supported)'
example:
  - 'error: invalid source release: 21'
  - '    error: release version 21 not supported'
links:
  - https://docs.gradle.org/current/userguide/toolchains.html
  - https://docs.gradle.org/current/userguide/building_java_projects.html
---

## Cause
The build file asks for the Java version in the message, but Gradle runs with an older
one. An older Java can't build code for a newer one.

## Fix
1. See which Java Gradle uses: `./gradlew --version`
   Install the newer JDK if you don't have it.
2. Best: tell the project which Java it needs, in `build.gradle`. Gradle then looks for
   it on the computer, also if it starts with another one:
   ```groovy
   java {
       toolchain {
           languageVersion = JavaLanguageVersion.of(21)
       }
   }
   ```
   Remove `sourceCompatibility` and `targetCompatibility`. They aren't needed then.
3. Or start Gradle with the newer Java:
   `JAVA_HOME=/path/to/jdk-21 ./gradlew build`
   In Android Studio and IntelliJ, change the setting "Gradle JDK".
4. If the older Java must stay, ask for this version (here 17). Your code can't use
   anything newer then. Change `targetCompatibility` too, if you have it:
   ```groovy
   java {
       sourceCompatibility = JavaVersion.VERSION_17
   }
   ```

If you run `javac` yourself, without Gradle, use the `javac` of the newer JDK.
