---
title: This Python value has another type than you think
match: 'AttributeError: ''[^'']+'' object has no attribute '''
example:
  - 'AttributeError: ''list'' object has no attribute ''split'''
  - 'AttributeError: ''NoneType'' object has no attribute ''strip'''
links:
  - https://docs.python.org/3/library/exceptions.html#AttributeError
  - https://docs.python.org/3/library/re.html#match-objects
---

## Cause
After the dot is a name that this value doesn't have. The first word in quotes is its real
type. Very often it's `NoneType`: a function gave back nothing, and the code uses that.

## Fix
1. Look at the value right before the line in the error: `print(type(value), value)`
2. For `NoneType`, check where the value comes from. A function without `return` gives
   back `None`, and so does `re.search` when it finds nothing. Check it first:
   ```python
   match = re.search(r"\d+", text)
   if match is None:
       print("There is no number in:", text)
   else:
       print(match.group())
   ```
3. `append` and `sort` change the list and give back `None`. Don't save their result:
   ```python
   names = names.append("Ada")  # wrong: names is None now
   names.append("Ada")          # right
   ```
4. For `list`, you may want one item and not the whole list: `lines[0].split()`, or
   `for line in lines:`
5. For `dict`, use `user["name"]` and not `user.name`.
6. If the type is right, compare the name after the dot letter by letter.
