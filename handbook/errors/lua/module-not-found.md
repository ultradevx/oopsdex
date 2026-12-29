---
title: Lua can't find a module
match: 'module .[^ ]+. not found:'
example: 'lua: main.lua:1: module ''socket'' not found:'
links: https://www.lua.org/manual/5.4/manual.html#6.3
---

## Cause
`require` looked in every folder of `package.path` and `package.cpath` and found no such
module: it isn't installed, its name has a typo, or your own file is somewhere else.

## Fix
Install the module, for example `socket`:

```sh
luarocks install luasocket
```

For your own file `lib/util.lua`, add its folder to the search path first:

```lua
package.path = 'lib/?.lua;' .. package.path
local util = require('util')
```
