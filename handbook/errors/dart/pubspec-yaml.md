---
title: pubspec.yaml has a line that isn't valid YAML
match: 'Error on line \d+, column \d+ of .*pubspec\.yaml: Expected .:.'
example: 'Error on line 7, column 3 of pubspec.yaml: Expected '':''.'
links: https://dart.dev/tools/pub/pubspec
---

## Cause
A line in `pubspec.yaml` is missing the `:` between a name and its value. The line number
in the message is often the one after the broken line.

## Fix
Look at the line in the message and the one above it, and add the colon:

```yaml
dependencies:
  http: ^1.0.0 # not: http ^1.0.0
```

Indent with spaces, not tabs, and then run the command again:

```sh
dart pub get   # or: flutter pub get
```
