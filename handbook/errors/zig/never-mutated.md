---
title: A Zig var never changes, so it must be const
match: 'error: local variable is never mutated'
example: 'main.zig:4:9: error: local variable is never mutated'
links: https://ziglang.org/documentation/master/#Assignment
---

## Cause
The variable is declared with `var`, but no code changes it. Since version 0.12, Zig
wants `const` for that.

## Fix
Write `const`:

```zig
const total: i32 = 5;
```

If the value should change, the line that changes it is missing, or it changes a copy
of the variable.
