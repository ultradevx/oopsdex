---
title: No Provider above this widget (Flutter)
match: 'Could not find the correct Provider<[^\n]+> above this'
example: 'Error: Could not find the correct Provider<CartModel> above this HomePage Widget'
links: https://pub.dev/packages/provider
---

## Cause
The widget that reads the value is not below the widget that provides it. This often
happens after `Navigator.push` to another page.

## Fix
1. Put the provider above `MaterialApp`, so every page is below it:
   `ChangeNotifierProvider(create: (_) => CartModel(), child: const MyApp())`
2. After adding a provider, do a hot restart, not only a hot reload.
