---
title: PowerShell can't call a method on an empty value
match: 'You cannot call a method on a null-valued expression'
example: 'You cannot call a method on a null-valued expression.'
links: https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_automatic_variables
---

## Cause
The value before `.Method()` is `$null`. The variable name has a typo, or the command that
should fill it returned nothing.

## Fix
1. Find the empty value: look at the line number in the error and print the variable.
2. Check it first: `if ($null -ne $user) { $user.ToString() }`
3. To find typos early, put `Set-StrictMode -Version Latest` at the top of the script.
