---
title: An Erlang module uses a function it doesn't define
match: '\bfunction \S+/\d+ undefined'
example:
  - 'cart.erl:5:5: function total/1 undefined'
  - 'arity.erl:5:5: function total/1 undefined, did you mean total/2?'
links: https://www.erlang.org/doc/system/modules.html
---

## Cause
The compiler looks for `total/1`, the function `total` with one argument, in the same
file and doesn't find it. If the message points to `-export`, the list names a function
that isn't there.

## Fix
1. Check the name, and count the arguments: `total/1` and `total/2` are two functions.
2. If the function is in another module, write that module's name before it:
   ```erlang
   show(Prices) ->
       shop:total(Prices).
   ```
   The other module must have it in its `-export` list.
3. If `-export` names a function that you deleted or renamed, change the list too.
