---
title: A field is read from a nil value in Lua
match: 'attempt to index a nil value'
example: 'lua: main.lua:12: attempt to index a nil value (global ''player'')'
links: https://www.lua.org/manual/5.4/manual.html
---

## Cause
The code reads a field of something that is `nil`: a variable that was never set, a typo
in its name, or a function that returned nothing.

## Fix
The message names the value. Set it before you use it, or check it first:

```lua
local player = find_player()
if player then
  print(player.health)
end
```
