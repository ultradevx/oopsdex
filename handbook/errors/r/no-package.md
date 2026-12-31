---
title: An R package isn't installed
match: 'there is no package called '
example:
  - 'Error in library(dplyr) : there is no package called ‘dplyr’'
  - 'Error in loadNamespace(x) : there is no package called ''dplyr'''
links:
  - https://stat.ethz.ch/R-manual/R-devel/library/base/html/library.html
  - https://cran.r-project.org/doc/manuals/r-release/R-admin.html#Installing-packages
---

## Cause
The package isn't installed for this R, or its name has a typo. `library(Dplyr)` fails
too, because R cares about capital letters. After a new R version, or in another program,
R can also look in a different folder.

## Fix
1. Install the package that the message names, once, in R:
   ```r
   install.packages("dplyr")
   library(dplyr)
   ```
2. In a script or on a server, also say where to download from:
   `Rscript -e 'install.packages("dplyr", repos = "https://cloud.r-project.org")'`
3. Is it installed, but the error stays? Run `.libPaths()` in both places, for example in
   RStudio and with `Rscript -e '.libPaths()'`. They must show the folder of the package.

Don't replace `library()` with `require()`. It only prints a warning, and the script then
fails later with a stranger error.
