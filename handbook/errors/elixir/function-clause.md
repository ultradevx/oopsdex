---
title: No clause of an Elixir function fits the arguments
match: '\(FunctionClauseError\) no function clause matching'
example: '** (FunctionClauseError) no function clause matching in Shop.price/1'
links: https://hexdocs.pm/elixir/FunctionClauseError.html
---

## Cause
The function exists, but none of its patterns and guards (`when ...`) accepts these
arguments. Very often, one of them is `nil`.

## Fix
1. Look at the arguments below the message: "The following arguments were given to".
2. If a value is wrong there, fix the code that calls the function.
3. If the value is allowed, add a clause for it:
   ```elixir
   def price(nil), do: "no price yet"
   def price(amount) when is_number(amount), do: "#{amount} EUR"
   ```

Don't add a clause that accepts everything and returns `nil`. It hides the wrong value,
and the error comes back somewhere else.
