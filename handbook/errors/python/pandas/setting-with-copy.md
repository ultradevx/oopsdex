---
title: pandas may be changing a copy of your data
match:
  - 'SettingWithCopyWarning'
  - 'ChainedAssignmentError: A value is being set on a copy'
example:
  - 'SettingWithCopyWarning: A value is trying to be set on a copy of a slice from a DataFrame.'
  - 'ChainedAssignmentError: A value is being set on a copy of a DataFrame or Series through chained assignment.'
links: https://pandas.pydata.org/docs/user_guide/copy_on_write.html
---

## Cause
You changed a part taken from a table. pandas can't be sure the change reaches the
original, and in pandas 3 a chained change never does.

## Fix
1. To change the original, use one step: `df.loc[df.a > 1, "b"] = 0`
2. To change only the part, copy it first: `part = df[df.a > 1].copy()`
3. Don't write two brackets in a row to assign: `df[mask]["b"] = 0`
