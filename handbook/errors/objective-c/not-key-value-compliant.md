---
title: A storyboard or a key names a property that isn't there
match:
  - 'this class is not key value coding-compliant for the key'
  - 'NSUnknownKeyException, reason: Unable to (?:set|find) value for '
example:
  - 'Terminating app due to uncaught exception ''NSUnknownKeyException'', reason: ''[<ViewController 0x7f8> setValue:forUndefinedKey:]: this class is not key value coding-compliant for the key titleLabel.'''
  - 'Uncaught exception NSUnknownKeyException, reason: Unable to find value for key "nme" of object <User: 0x5638826b5890> (User)'
links:
  - https://developer.apple.com/library/archive/documentation/Cocoa/Conceptual/LoadingResources/CocoaNibs/CocoaNibs.html
  - https://developer.apple.com/library/archive/documentation/Cocoa/Conceptual/KeyValueCoding/index.html
---

## Cause
Something asks an object for a property by its name, and the class has no such property.
Mostly it's a storyboard: an outlet was renamed or deleted in the code, but the old
connection is still there. The message has the class, and at the end the name.

## Fix
1. Open the storyboard or the `.xib` of this class. Click on the view controller with the
   right mouse button. Remove the connection with the name from the message, and connect
   the outlet again if you need it.
2. Or give the property in the code its old name back:
   `@property (weak, nonatomic) IBOutlet UILabel *titleLabel;`
3. If the message says `UIViewController` and not your own class, the storyboard doesn't
   know your class. Select the view controller, and write your class into "Class" in the
   Identity Inspector.
4. If the key comes from your own code, like `[user setValue:@"Ana" forKey:@"nme"]`, it
   must be the exact name of a property, here `name`.
