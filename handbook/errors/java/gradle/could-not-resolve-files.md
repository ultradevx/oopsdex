---
title: Gradle can't find or download a library
match: 'Could not resolve all (?:files|artifacts|dependencies|task dependencies) for configuration '''
example:
  - 'Could not resolve all files for configuration '':app:debugRuntimeClasspath''.'
  - '> Could not resolve all files for configuration '':compileClasspath''.'
  - '> Could not resolve all artifacts for configuration ''classpath''.'
links:
  - https://docs.gradle.org/current/userguide/declaring_repositories.html
  - https://docs.gradle.org/current/userguide/viewing_debugging_dependencies.html
---

## Cause
Your project needs something, mostly a library, and Gradle couldn't get it. This line is
only the headline. The next lines say what is missing, and why.

## Fix
Look at the lines below this one:

1. `Could not find com.example:name:1.0`: there is no library with this name and version
   in the places where Gradle looked. Check the spelling and the version. You can search
   on https://central.sonatype.com.
2. `because no repositories are defined`: say where Gradle should look, in `build.gradle`:
   ```groovy
   repositories {
       mavenCentral()
   }
   ```
   An Android project needs `google()` there too. New projects have this block in
   `settings.gradle`, inside `dependencyResolutionManagement`.
3. `No cached version ... available for offline mode`: Gradle isn't allowed to use the
   internet. Run it without `--offline`. In Android Studio, turn off the offline mode.
4. `Could not GET`, a timeout or an unknown host: Gradle can't reach the server. Check
   your internet, your VPN and your proxy, and try again.
   With `status code 401` or `403`, a server refused the download. For a private library,
   check the password or token in the `credentials` of its repository.
5. `Cannot find a Java installation`: the project asks for a JDK that isn't on this
   computer. Install the version in the message.
