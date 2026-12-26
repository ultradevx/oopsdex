---
title: Riverpod has no ProviderScope around the app
match: 'Bad state: No ProviderScope found'
example: 'Bad state: No ProviderScope found'
links: https://riverpod.dev/docs/introduction/getting_started
---

## Cause
Riverpod keeps its values in a `ProviderScope` widget, and none is above your widget.

## Fix
1. Put it around the whole app:
   `runApp(const ProviderScope(child: MyApp()));`
2. A widget test needs it too:
   `await tester.pumpWidget(const ProviderScope(child: MyApp()));`
