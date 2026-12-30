---
title: A Clojure function gets too many or too few arguments
match: 'Wrong number of args \([^)]+\) passed to: '
example: 'Wrong number of args (1) passed to: user/greet'
links: https://clojure.org/guides/learn/functions
---

## Cause
The function in the message takes more or fewer arguments. The number in brackets is how
many it got. A name with `fn--` is a function without a name, like `#(...)`.

## Fix
1. Compare your call with the `defn` of the function. In the REPL, this shows what it
   takes: `(clojure.repl/doc greet)`
2. If an argument should be optional, give the function two forms:
   ```clojure
   (defn greet
     ([name] (greet "Hi" name))
     ([greeting name] (str greeting ", " name)))
   ```
3. In `#(...)`, Clojure counts the `%` signs. `#(str "x")` takes nothing, so `map` can't
   use it. Write `(fn [_] (str "x"))`. For two arguments, use `%1` and `%2`.
4. `map` over a hash map gives one pair, and not two arguments. Take it apart with a
   second pair of brackets: `(map (fn [[k v]] (str k v)) {:a 1})`
