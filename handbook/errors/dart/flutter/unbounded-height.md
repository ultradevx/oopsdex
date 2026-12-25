---
title: A ListView has no height limit inside a Column (Flutter)
match: 'Vertical viewport was given unbounded height'
example: 'Vertical viewport was given unbounded height.'
links: https://docs.flutter.dev/testing/common-errors
---

## Cause
A `ListView` wants as much height as it can get, and a `Column` gives no limit, so
Flutter cannot size the list.

## Fix
1. Wrap the list in `Expanded`, so it fills the room that is left:
   `Expanded(child: ListView(...))`
2. For a short list, `shrinkWrap: true` also works. It is slow for long lists.
