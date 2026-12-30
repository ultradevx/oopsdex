---
title: R doesn't know this variable or column
match: '(^[ !]*|Error ?: (! )?|Error in .+: )object [''‘][^''’]+[''’] not found\s*$'
example:
  - 'Error: object ''df'' not found'
  - 'Error in eval(e, x, parent.frame()) : object ''mgp'' not found'
  - '! object ''mgp'' not found'
links:
  - https://cran.r-project.org/doc/manuals/r-release/R-intro.html#Scope
  - https://stat.ethz.ch/R-manual/R-devel/library/base/html/get.html
---

## Cause
Nothing with this name exists here. Often the line that makes it didn't run yet, the name
has a typo, or it is a column and R looked for a variable.

## Fix
1. Run the lines above first, from the top. `ls()` shows what exists now. `Rscript` and
   the Knit button of RStudio start empty, and don't see what you made in the console.
2. Check the spelling. `Sales` and `sales` are two different names.
3. Is it text, like a file name or a package to install? Then it needs quotes:
   ```r
   df <- read.csv("data.csv")
   install.packages("dplyr")
   ```
4. Is it a column? `names(df)` shows the right names. Outside of functions like `filter`
   or `mutate`, write the table first: `mean(df$price)`
5. With `filter(df, price > 30)`, load `dplyr` first: `library(dplyr)`. Without it, R uses
   its own `filter`, which knows nothing about columns.
