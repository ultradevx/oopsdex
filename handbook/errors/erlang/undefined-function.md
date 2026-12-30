---
title: An Erlang function doesn't exist or isn't exported
match:
  - 'exception error: undefined function \S+/\d+'
  - '\{undef,(\[\{|$)'
  - '\{''(module could not be loaded|function not exported)'','
example:
  - '** exception error: undefined function shop:total/1'
  - '{undef,[{shop,total,[[1,2]],[]}]}'
  - '** {''function not exported'','
links:
  - https://www.erlang.org/doc/system/errors.html
  - https://www.erlang.org/doc/system/modules.html
---

## Cause
The module has no exported function with this name and this number of arguments, or
Erlang can't find the module. `shop:total/1` means: `total` in the module `shop`, with
one argument.

## Fix
1. Check the name, and count the arguments.
2. Add the function to `-export` and compile the module again, for example with
   `c(shop).` in the shell:
   ```erlang
   -module(shop).
   -export([price/1, total/1]).
   ```
3. If the whole module is missing, compile it, and start Erlang with the folder of its
   `.beam` file: `erl -pa ebin`. In a rebar3 project, `rebar3 shell` does both for you.
4. If the module is in a package, add that to `deps` in `rebar.config`.
