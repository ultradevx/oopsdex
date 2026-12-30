---
title: Clojure doesn't know this name
match: 'Unable to resolve symbol: \S+ in this context'
example: 'Unable to resolve symbol: total in this context'
links:
  - https://clojure.org/guides/learn/namespaces
  - https://clojure.org/reference/namespaces
---

## Cause
The name isn't defined at this place. Clojure reads a file from top to bottom, so a
function must stand above the line that uses it. Or the name comes from another
namespace that this file doesn't load. The line above has the file, line and column.

## Fix
1. Check the spelling. `total` and `Total` are two different names.
2. If your own `defn` is further down in the file, move it up. Or announce the name at the
   top of the file: `(declare total)`
3. If it's from another namespace, load it, and write its short name in front:
   ```clojure
   (ns shop.core
     (:require [clojure.string :as str]))

   (println (str/join ", " ["a" "b"]))
   ```
4. If it only fails in the REPL, you may be in another namespace. Load yours first:
   `(require '[shop.core :as shop])`, then `(shop/price)`.
5. A name from `let`, or an argument of a function, only exists inside of it.
