---
title: An Objective-C object doesn't have this method
match:
  - 'unrecognized selector sent to (?:instance|class) 0x'
  - 'reason: \w+\((?:instance|class)\) does not recognize \w'
example:
  - '-[__NSCFNumber length]: unrecognized selector sent to instance 0x8a3c'
  - 'Uncaught exception NSInvalidArgumentException, reason: -[NSNull length]: unrecognized selector sent to instance 0x56353f4ad260'
  - 'Uncaught exception NSInvalidArgumentException, reason: GSInlineArray(instance) does not recognize addObject:'
links:
  - https://developer.apple.com/documentation/xcode/reading-an-exception-message
  - https://developer.apple.com/library/archive/documentation/Cocoa/Conceptual/ProgrammingWithObjectiveC/WorkingwithObjects/WorkingwithObjects.html
  - https://developer.apple.com/library/archive/qa/qa1490/_index.html
---

## Cause
Your code called a method that this object doesn't have. The message has both: first the
real class of the object, then the method. Often the object isn't what you think.

## Fix
1. Compare the class with what you expect. In JSON, a value can be a number and not a
   text. If you want a text, convert it:
   ```objc
   id value = user[@"zip"];
   NSString *zip = [value isKindOfClass:[NSNumber class]] ? [value stringValue] : value;
   ```
2. If it says `NSNull`, the JSON has a `null` there. Ask before you use the value:
   `if ([city isKindOfClass:[NSString class]]) { ... }`
3. If it says `NSArray` and `addObject:`, the list can't be changed. A property with
   `copy` does this, also for an `NSMutableArray`. Use `strong` in place of `copy`.
4. If it's the action of a button or a timer, count the colons. `@selector(save:)` needs
   `- (void)save:(id)sender`, and `@selector(save)` needs `- (void)save`.
5. If the method is a category from a static library, add `-ObjC` to "Other Linker Flags"
   in the Build Settings of Xcode.
