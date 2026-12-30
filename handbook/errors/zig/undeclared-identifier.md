---
title: Zig doesn't know this name
match: '\.zig:\d+:\d+: error: use of undeclared identifier'
example: 'main.zig:4:19: error: use of undeclared identifier ''add'''
links: https://ziglang.org/documentation/master/#import
---

## Cause
The name doesn't exist at this place: it has a typo, it was declared inside another
`{ }` block, or it is in another file.

## Fix
1. Check the spelling, including capital letters.
2. If the name is `std`, this line is missing at the top of the file:
   ```zig
   const std = @import("std");
   ```
3. If a function is in another file, here `math.zig`, import that file and write its
   name before the function:
   ```zig
   const math = @import("math.zig");

   const total = math.add(1, 2);
   ```
   In `math.zig`, the function must start with `pub fn`.
