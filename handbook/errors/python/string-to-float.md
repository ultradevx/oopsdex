---
title: Python can't turn this text into a number
match: '\bValueError: could not convert string to float\b'
example: 'ValueError: could not convert string to float: ''12,5'''
links:
  - https://docs.python.org/3/library/functions.html#float
---

## Cause
`float()` got a text that isn't a number for Python. The message shows the text. Usual
reasons are a comma instead of a dot, a sign such as `$`, an empty text, or the first
line of a CSV file with the column names.

## Fix
1. Clean the text first:
   ```python
   float("12,5".replace(",", "."))
   float("$5".lstrip("$"))
   ```
2. Skip the heading line of a CSV file with `next(reader)`, and skip empty values.
3. If the text comes from a person, catch the error and ask again:
   `except ValueError:`
4. In pandas, `pd.to_numeric(column, errors="coerce")` turns bad values into `NaN`, so
   you can find them.
