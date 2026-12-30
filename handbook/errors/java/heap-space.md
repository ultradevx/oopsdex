---
title: Java has no memory left
match: 'java\.lang\.OutOfMemoryError: Java heap space'
example: 'java.lang.OutOfMemoryError: Java heap space'
links:
  - https://docs.oracle.com/en/java/javase/21/troubleshoot/troubleshooting-memory-leaks.html
  - https://docs.gradle.org/current/userguide/config_gradle.html#sec:configuring_jvm_memory
---

## Cause
Java only takes a certain amount of memory for its objects. Your program needed more.
Either it needs a lot at once, or it keeps things that it no longer needs.

## Fix
1. Give it more, and see if that's enough. `2g` means 2 GB:
   `java -Xmx2g -jar shop.jar`
   - If the error comes while building with Gradle, write in `gradle.properties`:
     `org.gradle.jvmargs=-Xmx2g`
   - For Maven, set `MAVEN_OPTS=-Xmx2g`
2. If it comes back later, the program probably keeps too much. Look for lists and maps
   that only grow, mostly `static` ones, and for a cache without a limit.
3. Don't load everything at once. Read a file line by line with `Files.lines()`, and take
   rows from the database in pages.
4. To see what fills the memory, let Java write it into a file:
   `java -XX:+HeapDumpOnOutOfMemoryError -jar shop.jar`
   Open the `.hprof` file with VisualVM or Eclipse MAT.

Don't give Java more than the computer or the container has. The system then kills the
program, without a message from Java. The `.hprof` file has everything that was in memory,
also passwords. Don't share it.
