---
title: No clause of an Erlang function fits the arguments
match:
  - 'exception error: no function clause matching'
  - '\{function_clause,(\[\{|$)'
example:
  - '** exception error: no function clause matching shop:price(-1) (shop.erl, line 4)'
  - '{function_clause,[{shop,price,[-1],[{file,"shop.erl"},{line,4}]}]}'
links: https://www.erlang.org/doc/system/errors.html
---

## Cause
The function exists, but none of its patterns and guards (`when ...`) accepts these
arguments. The message shows them: here, the function got `-1`.

## Fix
1. If the value is wrong, fix the code that calls the function. The next lines of the
   error show where that is.
2. If the value is allowed, add a clause for it. Clauses end with `;`, the last one with
   `.`:
   ```erlang
   price(Amount) when Amount >= 0 -> {Amount, eur};
   price(_Amount) -> {error, negative_price}.
   ```
