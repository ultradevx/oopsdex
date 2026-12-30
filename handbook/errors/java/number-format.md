---
title: Java can't read this text as a number
match: 'java\.lang\.NumberFormatException: (?:For input string: "|Cannot parse null string|empty String)'
example:
  - 'java.lang.NumberFormatException: For input string: "12.50"'
  - 'java.lang.NumberFormatException: Cannot parse null string'
links:
  - https://docs.oracle.com/en/java/javase/21/docs/api/java.base/java/lang/Integer.html
  - https://docs.oracle.com/en/java/javase/21/docs/api/java.base/java/text/NumberFormat.html
---

## Cause
The text in the quotes was meant to be a number, but something in it doesn't fit.
`Integer.parseInt()` only takes digits, with `-` or `+` in front.

## Fix
Look at the text in the quotes:

1. `"12.50"` has a dot. Use `Double.parseDouble(text)`. For money, use
   `new BigDecimal(text)`, because it doesn't round.
2. `" 5"` has a space. Remove it: `Integer.parseInt(text.trim())`
3. `""` or `null` is empty. Ask first: `if (text == null || text.isBlank())`
4. `"99999999999"` is too big for `int`. Use `Long.parseLong(text)`
5. `"1,000"` or `"1,5"` has a comma. Read it the way people in that country write it:
   `NumberFormat.getInstance(Locale.GERMANY).parse("1,5")`
6. If it comes from a person, it can always be wrong. Catch the error and ask again:
   ```java
   try {
       age = Integer.parseInt(text);
   } catch (NumberFormatException e) {
       System.out.println("Please type a number, like 42.");
   }
   ```

Don't use 0 when the text is wrong. A price of 0 looks real, and nobody notices.
