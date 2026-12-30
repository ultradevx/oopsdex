---
title: A Zig number is too big or too small for its type
match: 'thread \d+ panic: integer overflow'
example: 'thread 1091 panic: integer overflow'
links: https://ziglang.org/documentation/master/#Integer-Overflow
---

## Cause
The result of a calculation doesn't fit. A `u8` goes from 0 to 255, so `250 + 10` is too
big. An unsigned type like `u32` or `usize` can't go below 0, so `3 - 5` fails too.

## Fix
The lines below the message show the calculation. Choose what should happen:

1. The number may be that big: use a bigger type, like `u32` and not `u8`.
2. A result below 0 makes no sense: check it first.
   ```zig
   if (used > have) return 0;
   return have - used;
   ```
3. It must never fail: `a +| b` stops at the highest number, and `a +% b` starts again
   at the lowest one. For minus, use `-|` and `-%`.
4. You want to handle it as an error:
   ```zig
   const sum = try std.math.add(u8, a, b);
   ```

Don't switch to `ReleaseFast` or `ReleaseSmall` to get rid of the message. They don't
check this, and the program goes on with a wrong number.
