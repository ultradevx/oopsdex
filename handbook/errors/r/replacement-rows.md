---
title: A new column in R has too many or too few values
match: 'replacement has \d+ rows?, data has \d+'
example:
  - 'replacement has 3 rows, data has 5'
  - 'replacement has 1 row, data has 0'
links: https://stat.ethz.ch/R-manual/R-devel/library/base/html/Extract.data.frame.html
---

## Cause
A column needs one value for each row of the data frame. The new values are more or fewer.
"replacement has 0 rows" often means a typo: `df$prise * 2` is empty if the column is
called `price`.

## Fix
1. Compare the two: `nrow(df)` and `length(x)`. For 0 rows, check the names: `names(df)`
2. Calculate the new column from the same data frame, not from a filtered copy:
   ```r
   df$double <- df$price * 2
   ```
3. For the same value in all rows, give one: `df$total <- 0`
4. Do the values come from another table? Join them by a column that both have. Rows
   without a partner get `NA`:
   ```r
   df <- merge(df, other, by = "id", all.x = TRUE)
   ```
5. For `residuals()` of a model, missing values are left out. Keep their place with
   `lm(price ~ id, df, na.action = na.exclude)`.

Don't fill up the values with `rep()` only to get the right length. The numbers then stand
in the wrong rows.
