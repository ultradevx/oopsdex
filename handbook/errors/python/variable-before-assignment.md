---
title: A Python function uses its variable before it has a value
match:
  - 'UnboundLocalError: local variable ''[^'']+'' referenced before assignment'
  - 'UnboundLocalError: cannot access local variable ''[^'']+'' where it is not associated'
example:
  - 'UnboundLocalError: local variable ''count'' referenced before assignment'
  - 'UnboundLocalError: cannot access local variable ''count'' where it is not associated with a value'
links: https://docs.python.org/3/faq/programming.html#why-am-i-getting-an-unboundlocalerror-when-the-variable-has-a-value
---

## Cause
If a function sets a variable anywhere, this name belongs to the function, in all of its
lines. A variable outside with the same name isn't used then. Here, the function reads its
own variable before it has set it.

## Fix
1. If the value comes from outside, like with `count += 1`, give it to the function and
   take the result back. This is the best way:
   ```python
   def add_one(count):
       return count + 1

   count = add_one(count)
   ```
2. If the variable is only set inside `if`, `for` or `try`, that part may not have run.
   Set it before:
   ```python
   def find(names, wanted):
       result = None
       for name in names:
           if name == wanted:
               result = name
       return result
   ```
3. If the function must change the variable outside, say so in its first line:
   `global count`
   For a variable of a function around it, it's `nonlocal count`. Use this rarely: it gets
   hard to see who changes the value.
