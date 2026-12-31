---
title: An Objective-C array has no element at this place
match:
  - 'index \(?\d+\)? beyond bounds (?:\[\d+ \.\. \d+\]|\(\d+\)|for empty )'
  - 'NSRangeException, reason: Index \d+ is out of range \d+'
example:
  - '*** -[__NSArrayI objectAtIndex:]: index 3 beyond bounds [0 .. 2]'
  - '*** -[__NSArray0 objectAtIndex:]: index 12 beyond bounds for empty array'
  - 'Uncaught exception NSRangeException, reason: Index 3 is out of range 3 (in ''objectAtIndex:'')'
links:
  - https://developer.apple.com/documentation/xcode/reading-an-exception-message
  - https://developer.apple.com/library/archive/documentation/Cocoa/Conceptual/ProgrammingWithObjectiveC/FoundationTypesandCollections/FoundationTypesandCollections.html
---

## Cause
An array starts to count at 0. With 3 elements, the places are 0, 1 and 2, so place 3
doesn't exist. An empty array has no place at all.

## Fix
1. Check the number before you use it:
   ```objc
   if (i < names.count) {
       NSLog(@"%@", names[i]);
   }
   ```
2. For the first or last element, use `names.firstObject` and `names.lastObject`. They
   give `nil` for an empty array, and don't crash.
3. For a loop, do without numbers: `for (NSString *name in names) { ... }`
4. If the number is 18446744073709551615, it's -1. Often it's `names.count - 1` with an
   empty array.
5. If it's 9223372036854775807, `indexOfObject:` found nothing. Compare its result with
   `NSNotFound` first.
6. In a table, count the rows of the same array that you read: `return self.names.count;`
   Call `reloadData` each time after you change it.
