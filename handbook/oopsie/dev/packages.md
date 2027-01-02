---
title: Do my packages have security problems?
asks:
  - 'check my npm packages'
  - 'are my dependencies vulnerable'
  - 'check package-lock.json'
  - 'composer packages with known problems'
do: open-packages
page: check/
---
## Answer
The page Check reads the lists of your project, like `package-lock.json`. After a click, it asks two public lists about the names and versions, never about your code.

In the terminal, use `oopsdex packages`.

## In the app
The page Packages reads the lists of your project, and first shows exactly what it would send. Only a click asks the public lists.
