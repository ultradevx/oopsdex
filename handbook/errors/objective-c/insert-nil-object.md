---
title: nil is put into an Objective-C array or dictionary
match:
  - '(?:[-+]\[\w+ [\w:]+\]: |setObjectForKey: )(?:object|key) cannot be nil'
  - '[-+]\[\w+ [\w:]+\]: attempt to insert nil (?:object|value|key)'
  - 'reason: Tried to (?:add|init|insert) .*\bnil\b'
example:
  - 'Terminating app due to uncaught exception ''NSInvalidArgumentException'', reason: ''*** -[__NSArrayM insertObject:atIndex:]: object cannot be nil'''
  - 'reason: ''*** -[__NSPlaceholderArray initWithObjects:count:]: attempt to insert nil object from objects[1]'''
  - 'Uncaught exception NSInvalidArgumentException, reason: Tried to add nil value for key ''name'' to dictionary'
links:
  - https://developer.apple.com/documentation/xcode/reading-an-exception-message
  - https://developer.apple.com/library/archive/documentation/Cocoa/Conceptual/ProgrammingWithObjectiveC/FoundationTypesandCollections/FoundationTypesandCollections.html
  - https://developer.apple.com/documentation/foundation/nsnull
---

## Cause
Arrays and dictionaries can't hold `nil`. One of your values is `nil`: it was never set,
or a method found nothing. With `@[a, b]` and `@{key: value}`, it's the same.

## Fix
1. Find the line in your code below the message, and look at which value is `nil`. In
   `objects[1]`, the number is its place, and the first one is 0.
2. If the value can be missing, ask first:
   ```objc
   if (name != nil) {
       [names addObject:name];
   }
   ```
3. Or use something else in its place: `@{@"name": name ?: @"unknown"}`
4. In a dictionary, `[user setValue:name forKey:@"name"]` is fine with `nil`. It then
   removes the key.
5. To keep an empty place in a list, use `[NSNull null]`. The code that reads the list
   must know about it, because `NSNull` isn't a text or a number.
