---
title: The native part of a Flutter package is missing
match: 'MissingPluginException\(No implementation found for method \S+ on channel'
example: 'MissingPluginException(No implementation found for method getAll on channel plugins.flutter.io/shared_preferences)'
links: https://docs.flutter.dev/platform-integration/platform-channels
---

## Cause
Dart called a part of a package that is written for the system, such as Android or iOS,
and the running app does not have it.

## Fix
1. Stop the app completely and start it again. Hot reload does not add a new package.
2. If that is not enough: `flutter clean` and then `flutter pub get`
3. Check on the package page that it supports your system, such as Windows or the web.
4. In a test there is no native part, so use the package's test values or a mock.
