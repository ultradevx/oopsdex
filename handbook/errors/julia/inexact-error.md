---
title: A number doesn't fit into this Julia type
match: 'InexactError: .+\('
example:
  - 'ERROR: InexactError: Int64(2.5)'
  - 'ERROR: LoadError: InexactError: trunc(UInt8, 300)'
links: https://docs.julialang.org/en/v1/manual/mathematical-operations/#Numerical-Conversions
---

## Cause
Julia changes a number only if nothing gets lost. `2.5` isn't a whole number, `300` is too
big for `UInt8`, `-1` can't be a `UInt`, and `NaN` can't be an `Int`.

## Fix
1. Choose how to round: `round(Int, x)`, always down with `floor(Int, x)`, or always up
   with `ceil(Int, x)`. In the middle, `round` takes the even number: 2.5 becomes 2.
2. For a whole number out of a division, use `div(7, 2)` instead of `Int(7 / 2)`.
3. Does an array only hold whole numbers? Make it with decimals:
   ```julia
   v = Float64[1, 2, 3]
   v[1] = 2.5
   ```
4. If the number is too big, use a bigger type, like `Int` instead of `UInt8`.
5. If it says `NaN` or `Inf`, find the calculation that made it, for example `0 / 0`.
