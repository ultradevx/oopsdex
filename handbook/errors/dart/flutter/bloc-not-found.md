---
title: No BlocProvider above this context (Flutter)
match: 'BlocProvider\.of\(\) called with a context that does not contain a \S+'
example: 'BlocProvider.of() called with a context that does not contain a CartBloc.'
links: https://bloclibrary.dev/flutter-bloc-concepts/
---

## Cause
The `BlocProvider` is not above the widget. A common case is one `build` method that
creates the provider and uses it with its own, older `context`.

## Fix
1. Read the Bloc from a new context, with a `Builder` or a widget of its own:
   `BlocProvider(create: (_) => CartBloc(), child: Builder(builder: (context) => ...))`
2. For a new page, pass the Bloc on with `BlocProvider.value`
