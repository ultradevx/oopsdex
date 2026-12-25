---
title: A Row or Column holds more than fits (Flutter)
match: 'A RenderFlex overflowed by [\d.]+ pixels'
example: 'A RenderFlex overflowed by 200 pixels on the right.'
links: https://docs.flutter.dev/testing/common-errors
---

## Cause
The children of a `Row` or `Column` need more room than there is. You see yellow and
black stripes on that side.

## Fix
1. In a `Row`, wrap the wide child in `Expanded` or `Flexible`, so it takes only the room
   that is left.
2. If a `Column` is too tall, put it in a `SingleChildScrollView`.
3. A screen that overflows only when the keyboard opens needs scrolling too.
