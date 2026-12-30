---
title: Clojure needs a list, but gets a single value
match: 'Don.t know how to create ISeq from: '
example: 'Don''t know how to create ISeq from: java.lang.Long'
links: https://clojure.org/reference/sequences
---

## Cause
Functions like `map`, `first` and `reduce` need something with elements, like a vector or
a map. They got a single value. The end of the message says what it is: `java.lang.Long`
is a number, and `user$orders` is the function `orders`.

## Fix
1. Check the order. The function comes first, and the list last: `(map inc [1 2])`
2. If you have only one value, put it in a vector: `(map inc [5])`
3. The same for several values: `(reduce + [1 2])`, and not `(reduce + 1 2)`.
4. If the message ends with the name of a function, you forgot to call it. Write
   `(map inc (orders))`, and not `(map inc orders)`.
