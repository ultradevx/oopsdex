---
title: This object has another type than your code says
match: 'java\.lang\.ClassCastException: \S.* cannot be cast to '
example: 'java.lang.ClassCastException: class java.lang.String cannot be cast to class java.lang.Integer'
links:
  - https://docs.oracle.com/en/java/javase/21/docs/api/java.base/java/lang/ClassCastException.html
  - https://docs.oracle.com/en/java/javase/21/language/pattern-matching-instanceof.html
---

## Cause
Your code says "this is an `Integer`", but the object is something else. The message has
both: first what it really is, then what your code wanted.

## Fix
1. Go to the first line below the message that is in your own code.
2. If you want to change a value into another type, a cast like `(Integer) text` can't do
   that. Use a method:
   - Text to number: `Integer.parseInt(text)`
   - Number to text: `String.valueOf(number)`
   - `Integer` to `Long`: `((Number) value).longValue()`
3. If there is no cast in this line, a list has the wrong things in it. Write the type
   when you make it, `List<Integer>` and not only `List`, and Java shows the wrong line.
4. If it says `LinkedTreeMap` or `LinkedHashMap`, the JSON library didn't know your type.
   With Gson, `List.class` isn't enough:
   `gson.fromJson(json, new TypeToken<List<User>>(){}.getType())`
5. If different types are fine here, ask first:
   `if (value instanceof Integer number) { ... }`

If both names in the message are the same, two class loaders loaded the class. This
happens with Spring's DevTools. Restart the program.
