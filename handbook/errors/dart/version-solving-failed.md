---
title: Dart packages ask for versions that do not fit together
match: 'version solving failed'
example: 'Because app depends on meta ^999.0.0 which doesn''t match any versions, version solving failed.'
links: https://dart.dev/tools/pub/versioning
---

## Cause
No set of package versions satisfies everything in `pubspec.yaml`. A package may ask for
a version that does not exist, clash with another one, or need a newer Dart.

## Fix
1. Read the message. It names the packages and often suggests a command.
2. Change the version of that package in `pubspec.yaml`, for example to `any`, then run
   `dart pub get` again.
3. See newer versions with `flutter pub outdated`
4. If it says your Dart SDK is too old, run `flutter upgrade`
