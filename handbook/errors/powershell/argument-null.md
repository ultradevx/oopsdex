---
title: PowerShell got an empty value for a parameter
match: 'Cannot bind argument to parameter ''[^'']+'' because it is null'
example: 'Cannot bind argument to parameter ''Path'' because it is null.'
links: https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_parameters
---

## Cause
The variable you passed to the command is `$null`. It may be a typo, a value that is
missing from a file, or an environment variable that isn't set.

## Fix
1. The message names the parameter. Print the variable you gave it.
2. For an environment variable, check that it exists: `Test-Path Env:APP_DIR`
3. Check before the call: `if ($path) { Get-Content -Path $path }`
