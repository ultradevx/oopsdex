---
title: setState ran after the page was closed (Flutter)
match: 'setState\(\) called after dispose\(\)'
example: 'setState() called after dispose(): _ProfilePageState#7ac54(lifecycle state: defunct, not mounted)'
links: https://docs.flutter.dev/testing/common-errors
---

## Cause
Something finished late, like a request or a timer, and called `setState` on a page that
is already closed.

## Fix
1. After an `await`, check before you update: `if (!mounted) return;`
2. Stop timers and subscriptions in `dispose()`, for example `timer?.cancel()`
