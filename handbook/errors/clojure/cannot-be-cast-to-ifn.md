---
title: Clojure calls a value that isn't a function
match: 'cannot be cast to (?:class )?clojure\.lang\.IFn'
example: 'class java.lang.String cannot be cast to class clojure.lang.IFn'
links: https://clojure.org/guides/learn/syntax
---

## Cause
In Clojure, `( )` calls the first thing inside as a function. Here, it's a value that
can't be called. The message starts with its type: `java.lang.String` is a text,
`java.lang.Long` is a number, and `clojure.lang.LazySeq` is a list, often from `map`.

## Fix
1. Look for one pair of brackets too many. `((str "a"))` calls the text that `str` gives
   back. Write `(str "a")`.
2. For a list of values, use square brackets: `[1 2 3]`, and not `(1 2 3)`.
3. To do several things in an `if`, put `do` in front:
   ```clojure
   (if ok
     (do (save)
         (println "saved")))
   ```
4. A keyword can read a map, but a text can't. For `{"name" "Ana"}`, write
   `(get user "name")`, and not `("name" user)`.
5. `map` and `swap!` call what you give them, so it must be a function: `(map inc [1 2])`
   and `(swap! counter inc)`. To only set a new value, write `(reset! counter 5)`.
