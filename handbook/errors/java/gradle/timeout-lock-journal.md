---
title: Another Gradle blocks a file that this build needs
match: 'Timeout waiting to lock .+\. It is currently in use by another (?:Gradle instance|process)'
example:
  - 'Timeout waiting to lock journal cache (/home/ana/.gradle/caches/journal-1). It is currently in use by another Gradle instance.'
  - '> Timeout waiting to lock journal cache (/root/.gradle/caches/journal-1). It is currently in use by another process.'
links: https://docs.gradle.org/current/userguide/gradle_daemon.html
---

## Cause
Gradle builds share the folder `~/.gradle`. Another Gradle holds a file there and didn't
give it back within a minute. Often it hangs, or it runs in another container, where this
Gradle can't talk to it.

## Fix
1. If another build is running, also one in your editor, wait until it's done.
2. Stop the Gradle processes in the background: `./gradlew --stop`
   This only stops those of the same Gradle version.
3. If it still fails, end the process that holds the file. Its number is in the lines
   below the error, after `Owner PID`. Check that it's a Gradle first (here 12821):
   ```sh
   ps -p 12821 -o args
   kill 12821
   ```
   If it hangs, only `kill -9 12821` ends it. On Windows: `taskkill /F /PID 12821`
4. If several containers or CI jobs use the same `~/.gradle`, give each one its own
   folder: `GRADLE_USER_HOME=/tmp/gradle-job-1 ./gradlew build`

Don't delete the file `journal-1.lock` while a Gradle is running. Two builds could then
write to the same files and break them.
