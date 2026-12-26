---
title: Python call is missing an argument
match: '\bmissing \d+ required positional arguments?: '
example: 'TypeError: Cart.add() missing 1 required positional argument: ''item'''
links:
  - https://docs.python.org/3/tutorial/classes.html#method-objects
---

## Cause
The function needs a value that the call doesn't give. The name at the end of the message
says which one. A method called on the class, `Cart.add("apple")`, gives the same
message, because the object is missing and `"apple"` takes its place.

## Fix
1. Pass the missing value: `cart.add("apple")`
2. Call a method on an object, not on the class:
   ```python
   cart = Cart()
   cart.add("apple")
   ```
3. If the value is optional, give it a default: `def add(self, item=None):`
