---
title: Lua calculates with a nil value
match: 'attempt to perform arithmetic on a nil value'
example: 'lua: main.lua:20: attempt to perform arithmetic on a nil value (field ''x'')'
links: https://www.lua.org/manual/5.4/manual.html
---

## Cause
A number is missing in a calculation: the variable or field was never set, its name is
misspelled, or a function returned nothing.

## Fix
Set the value named in the message before you calculate with it, or give it a default:

```lua
local x = (player.x or 0) + 1
```
