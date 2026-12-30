---
title: Your Swift code asks for an element that the array doesn't have
match: 'Fatal error: (?:Index|Array index is) out of range'
example:
  - 'Swift/ContiguousArrayBuffer.swift:600: Fatal error: Index out of range'
  - 'Swift/Array.swift:430: Fatal error: Array index is out of range'
links: https://developer.apple.com/documentation/swift/array
---

## Cause
Swift starts to count at 0. An array with 3 elements has the places 0, 1 and 2, so
`items[3]` crashes. An empty array has no place at all, so `items[0]` crashes too.

## Fix
1. The file in the message belongs to Swift, not to you. In Xcode, click on your own code
   in the list on the left to see the line.
2. For the first or last element, use `items.first` and `items.last`. They are `nil` if
   the array is empty.
3. For a loop, do without numbers: `for item in items`. If you need the number too:
   `for (i, item) in items.enumerated()`
4. Not sure about a number? Check it first: `if items.indices.contains(i) { ... }`
5. Don't remove elements inside of a loop like `for i in 0..<items.count`. The array gets
   shorter, but the loop doesn't. Use `items.removeAll { $0 == 2 }`
