---
title: R calculates with something that isn't a number
match: 'non-numeric argument to binary operator'
example:
  - 'Error in x + 1 : non-numeric argument to binary operator'
  - 'Error in df$price * df$n : non-numeric argument to binary operator'
links:
  - https://stat.ethz.ch/R-manual/R-devel/library/base/html/Arithmetic.html
  - https://stat.ethz.ch/R-manual/R-devel/library/base/html/numeric.html
---

## Cause
One side of `+`, `-`, `*` or `/` isn't a number. Often it is text like `"5"`, for example
a column with a word or a comma in it. It can also be a list or a function.

## Fix
1. Look at the type. `chr` means text: `str(df)`
2. Turn the text into numbers:
   ```r
   df$price <- as.numeric(df$price)
   ```
   Text that isn't a number becomes `NA`, with a warning. For `1,200`, remove the comma
   first: `as.numeric(gsub(",", "", df$price))`
3. Do you want to join text? R doesn't use `+` for that: `paste0("Total: ", 5)`

If the column is a factor, use `as.numeric(as.character(f))`. `as.numeric(f)` alone gives
the numbers of the levels, like 1 and 2, and no error.
