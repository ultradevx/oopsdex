---
title: pandas cannot use a whole column as True or False
match: 'The truth value of a (?:Series|DataFrame) is ambiguous'
example: 'ValueError: The truth value of a Series is ambiguous. Use a.empty, a.bool(), a.item(), a.any() or a.all().'
links: https://pandas.pydata.org/docs/user_guide/gotchas.html
---

## Cause
`if`, `and`, `or` or `not` got a whole column, which holds many values, not one.

## Fix
1. To filter rows, use `&`, `|` and `~`, with brackets: `df[(df.a > 1) & (df.b < 6)]`
2. To ask if any row matches: `if (df.a > 1).any():`
3. To ask if all rows match: `if (df.a > 1).all():`
