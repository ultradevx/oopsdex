---
title: Gradle doesn't know implementation() at this place
match: 'Could not find method \w+\(\) for arguments .* on object of type org\.gradle\.api\.internal\.artifacts\.dsl\.dependencies\.DefaultDependencyHandler'
example:
  - 'Could not find method implementation() for arguments [com.squareup.okhttp3:okhttp:4.12.0] on object of type org.gradle.api.internal.artifacts.dsl.dependencies.DefaultDependencyHandler.'
  - '> Could not find method compile() for arguments [com.squareup.okhttp3:okhttp:4.12.0] on object of type org.gradle.api.internal.artifacts.dsl.dependencies.DefaultDependencyHandler.'
links:
  - https://docs.gradle.org/current/userguide/java_library_plugin.html
  - https://docs.gradle.org/current/userguide/declaring_dependencies.html
---

## Cause
Words like `implementation` don't belong to Gradle itself. A plugin adds them, for example
`java` or the one for Android. This `build.gradle` has no such plugin, or uses the word
before the plugin is there. The lines above have the file and the line.

## Fix
1. If your project has a folder like `app`, you may be in the wrong file. Move the line
   from the `build.gradle` at the top to the one of the module, `app/build.gradle`.
2. If the plugin is missing, add it at the top of the file:
   ```groovy
   plugins {
       id 'java'
   }
   ```
3. If the file has `apply plugin: 'java'`, this line must stand above `dependencies`.
4. If it says `compile()`, the word is gone since Gradle 7. Write `implementation`, and
   `testImplementation` for `testCompile`.
5. If it says `api()`, use the plugin `java-library` and not `java`.
