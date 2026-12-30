---
title: Spring can't find this setting
match: 'Could not resolve placeholder ''[^'']+'' in value "'
example: 'Could not resolve placeholder ''shop.api.key'' in value "${shop.api.key}"'
links:
  - https://docs.spring.io/spring-boot/reference/features/external-config.html
  - https://docs.spring.io/spring-boot/reference/features/profiles.html
---

## Cause
Your code asks for a setting with `@Value("${...}")`, but it isn't in any file or variable
that Spring reads.

## Fix
1. Write it in `src/main/resources/application.properties`:
   `shop.api.key=...`
   Compare the name letter by letter.
2. If it's secret, don't write it into the file. Set it as an environment variable, in
   capital letters and with `_` instead of the dots:
   `export SHOP_API_KEY=...`
   Spring finds it by itself. In IntelliJ, it goes into the run configuration.
3. If it's in `application-dev.properties`, this file is only read with the profile `dev`:
   `--spring.profiles.active=dev`
4. If only the tests fail, there may be another `application.properties` in
   `src/test/resources`. Then the tests don't read yours. Add the setting there too.
5. If the program can work without it, give it a value for this case:
   `@Value("${shop.color:blue}")`

Don't do step 5 with a password or a key. The program then starts with a wrong one, and
you only notice it later.
