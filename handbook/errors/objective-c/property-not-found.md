---
title: This Objective-C class has no such property
match:
  - 'property ''\w+'' not found on object of type '''
  - 'property ''\w+'' cannot be found in forward class object '
example:
  - 'main.m:7:29: error: property ''nmae'' not found on object of type ''User *'''
  - 'main.m:6:21: error: property ''name'' cannot be found in forward class object ''User'''
links: https://developer.apple.com/library/archive/documentation/Cocoa/Conceptual/ProgrammingWithObjectiveC/EncapsulatingData/EncapsulatingData.html
---

## Cause
The compiler knows the type of the object, but this type has no property with this name.
The message has both.

## Fix
1. Check the spelling, also capital letters.
2. If it says `forward class object`, the file only has `@class User;`. Import the header
   at the top: `#import "User.h"`
3. If the property is in `User.m`, only this file can see it. Move the line with
   `@property` to the `@interface` in `User.h`.
4. If the type is `id`, the compiler doesn't know the class, and the dot doesn't work. Say
   what it is: `((User *)someone).name`
   For a list, write the type of its elements: `NSArray<User *> *users`
5. If the type has no `*`, like `'User'`, you wrote the name of the class. Use your
   variable: `user.name`, and not `User.name`.
