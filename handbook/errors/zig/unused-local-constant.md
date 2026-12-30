---
title: Zig doesn't allow an unused name
match: 'error: unused (local constant|local variable|function parameter|capture)'
example:
  - 'main.zig:4:11: error: unused local constant'
  - 'main.zig:8:9: error: unused local variable'
  - 'main.zig:3:16: error: unused function parameter'
links: https://ziglang.org/documentation/master/#Assignment
---

## Cause
The code gives something a name and never uses it. In Zig this is an error and not only
a warning, because it is often a mistake.

## Fix
1. Use the name, or delete the line.
2. If you need it later, tell Zig that you know about it:
   ```zig
   const total = 5;
   _ = total;
   ```
   Remove `_ = total;` when you use the name, or Zig says "pointless discard".
3. For a parameter that a function must have but doesn't need, write `_` as its name:
   ```zig
   fn add(a: i32, _: i32) i32 {
       return a;
   }
   ```
4. In a loop, leave out what you don't need: `for (items) |item|` and not
   `for (items, 0..) |item, i|`.
