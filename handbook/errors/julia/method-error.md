---
title: A Julia function doesn't take these types
match: 'MethodError: no method matching '
example:
  - 'ERROR: MethodError: no method matching +(::String, ::Int64)'
  - 'ERROR: LoadError: MethodError: no method matching area(::Float64, ::Int64)'
links: https://docs.julialang.org/en/v1/manual/methods/
---

## Cause
The function exists, but not for the types in the message, or not for this number of
values. `+(::String, ::Int64)` means text plus a whole number.

## Fix
1. Read the types in the message, and find the value with the wrong one. Under "Closest
   candidates", it is red, or marked with `!Matched`.
2. Join text and a number: `"Total: $(5)"` or `string("Total: ", 5)`
3. Calculate with a number that is still text: `parse(Int, "41") + 1`
   For a number with a point, use `parse(Float64, "4.5")`.
4. Calculate with each element of an array. Put a dot in front: `[1, 2, 3] .+ 1`
5. Is it your own function? `area(w::Int, h::Int)` doesn't take `2.5`. Allow all real
   numbers:
   ```julia
   area(w::Real, h::Real) = w * h
   ```
6. `::Nothing` means that a function before it returned nothing. Fix that one.
