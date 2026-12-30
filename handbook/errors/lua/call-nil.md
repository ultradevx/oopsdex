---
title: Lua calls a function that is nil
match: 'attempt to call a nil value'
example: 'lua: main.lua:3: attempt to call a nil value (global ''printf'')'
links: https://www.lua.org/manual/5.4/manual.html
---

## Cause
The name before `()` holds no function: a typo, a function that Lua doesn't have, or a
`local function` that is defined below the line that calls it.

## Fix
Check the spelling, and define your own functions above the first call. Lua has no
`printf`, so use `print` with `string.format`:

```lua
local function greet(name)
  print(string.format('Hello %s', name))
end

greet('Ann')
```
