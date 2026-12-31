---
title: Julia doesn't know this name
match: 'UndefVarError: .+ not defined'
example:
  - 'ERROR: UndefVarError: `totl` not defined in `Main`'
  - 'ERROR: LoadError: UndefVarError: `s` not defined in local scope'
links:
  - https://docs.julialang.org/en/v1/manual/variables-and-scoping/
  - https://docs.julialang.org/en/v1/manual/faq/
---

## Cause
Nothing with this name exists here: it has a typo, its package isn't loaded, or it was
made inside a loop or function and is used outside. "in local scope" means that the loop
or function has its own variable with this name, and this one has no value yet.

## Fix
1. Check the spelling, and that the line that sets the variable runs first.
2. For a function of a package, load the package. `mean` needs this:
   ```julia
   using Statistics
   println(mean([1, 2, 3]))
   ```
3. Does a loop change a variable that you made before it? In a script, put both into a
   function:
   ```julia
   function add(n)
       s = 0
       for i in 1:n
           s += i
       end
       return s
   end
   ```
   In a short script, `global s += i` inside the loop works too, but it is slower.
4. Inside a function, give the variable a value before the loop or the `if` that
   changes it.
