---
title: go_router has no page for this address (Flutter)
match: 'GoException: no routes for location: \S+'
example: 'GoException: no routes for location: /profile/42'
links: https://pub.dev/packages/go_router
---

## Cause
No `GoRoute` matches the address you opened, because of a typing mistake or a route that
is missing or nested in another one.

## Fix
1. Compare the address with your routes. A part like `42` needs `path: '/profile/:id'`
2. A route inside another one has no leading `/`, and is added to the path above it.
3. Give routes a `name` and use `context.goNamed('profile', pathParameters: {'id': '42'})`
