---
title: An Elixir function doesn't exist or is private
match: '\(UndefinedFunctionError\) function .+ is undefined'
example:
  - '** (UndefinedFunctionError) function Shop.total/1 is undefined or private'
  - '** (UndefinedFunctionError) function Shpo.total/1 is undefined (module Shpo is not available)'
links: https://hexdocs.pm/elixir/UndefinedFunctionError.html
---

## Cause
The module has no public function with this name and this number of arguments. `total/1`
means: the function `total` with one argument.

## Fix
1. Check the name and count the arguments. After "Did you mean", Elixir shows similar
   ones.
2. If the function starts with `defp`, only its own module can call it. Write `def`:
   ```elixir
   def total(prices), do: Enum.sum(prices)
   ```
3. "module ... is not available": the module's name has a typo or isn't complete, like
   `Cart` for `Shop.Cart`. If it comes from a package, add that to `deps` in `mix.exs`
   and run `mix deps.get`.
4. "function nil.name/0": the variable before the dot is `nil`. Find out why it is
   empty.
5. If you changed the code while `iex -S mix` is open, run `recompile()` there.
