---
title: Julia reads past the start or end of an array
match: 'BoundsError: attempt to access '
example:
  - 'ERROR: BoundsError: attempt to access 3-element Vector{Int64} at index [4]'
  - 'ERROR: LoadError: BoundsError: attempt to access 3-codeunit String at index [7]'
links: https://docs.julialang.org/en/v1/manual/arrays/#man-array-indexing
---

## Cause
The array, tuple or text has no element with this number. Julia counts from 1, so
`v[0]` never works for a normal array, and the last element is `v[length(v)]`.

## Fix
1. For the first and the last element, use `v[begin]` and `v[end]`.
2. In a loop, let Julia make the numbers: `for i in eachindex(v)`. If you only need the
   values, write `for x in v`.
3. A loop that reads `v[i + 1]` must stop one earlier:
   ```julia
   for i in 1:length(v)-1
       println(v[i + 1] - v[i])
   end
   ```
4. "0-element" means that the array is empty. Add an element with `push!(v, 5)`, because
   `v[1] = 5` can't make a new one.

`@inbounds` doesn't fix this. It only turns off the check, and the program can then read
wrong values or crash.
