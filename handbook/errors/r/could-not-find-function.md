---
title: R doesn't know this function
match: 'could not find function ["“][^"”]+["”]\s*$'
example:
  - 'Error in read_csv("data.csv") : could not find function "read_csv"'
  - 'Error in mtcars %>% head(1) : could not find function "%>%"'
links:
  - https://stat.ethz.ch/R-manual/R-devel/library/base/html/library.html
  - https://stat.ethz.ch/R-manual/R-devel/library/base/html/ns-dblcolon.html
---

## Cause
The package with this function isn't loaded, the name has a typo, or it is your own
function and its code didn't run yet. An installed package must still be loaded in every
new R session.

## Fix
1. Load the package at the top of the script:
   ```r
   library(readr)
   d <- read_csv("data.csv")
   ```
   Or name the package in the call: `d <- readr::read_csv("data.csv")`
2. For `%>%`, use `library(dplyr)`. Since R 4.1 you can also write `|>`, with no package.
3. Check the spelling. `Mean` doesn't exist, but `mean` does.
4. Is it your own function? Run its code first, or load its file: `source("fun.R")`

Does `library(readr)` say "there is no package called"? Install it first:
`install.packages("readr")`
