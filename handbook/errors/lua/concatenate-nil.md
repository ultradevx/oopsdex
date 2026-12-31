---
title: Lua joins text with a nil value
match: 'attempt to concatenate a nil value'
example: 'lua: main.lua:8: attempt to concatenate a nil value (local ''name'')'
links: https://www.lua.org/manual/5.4/manual.html
---

## Cause
One side of `..` is `nil`, for example a variable that was never set or a table field
that doesn't exist.

## Fix
Set the value named in the message, or give it a default:

```lua
print('Hello ' .. (name or 'friend'))
```
