---
title: PowerShell can't index into an empty variable
match: 'Cannot index into a null array'
example: 'Cannot index into a null array.'
links: https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_arrays
---

## Cause
The code asks for an item, like `$list[0]`, but `$list` is `$null`. Often the command
that should fill it found nothing, or the variable name has a typo.

## Fix
1. Print the variable just before the line that fails: `$null -eq $list`
2. Check it before you use it: `if ($list) { $list[0] }`
3. Make the result always an array: `$list = @(Get-ChildItem *.log)`. Then `.Count` is 0
   when nothing is found.
