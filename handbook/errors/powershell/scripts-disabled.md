---
title: PowerShell doesn't run scripts on this computer
match: 'cannot be loaded because running scripts is disabled on this system'
example: 'File C:\Users\ana\deploy.ps1 cannot be loaded because running scripts is disabled on this system.'
links: https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_execution_policies
---

## Cause
Windows has a setting called the execution policy. On many computers it is `Restricted`,
so PowerShell runs commands that you type, but no script file like `deploy.ps1`.

## Fix
1. See the setting: `Get-ExecutionPolicy -List`
2. Allow your own scripts for your user. Downloaded scripts still need a signature:
   `Set-ExecutionPolicy -Scope CurrentUser RemoteSigned`
3. Run the script again: `.\deploy.ps1`
4. If it comes from the internet and you read it and trust it: `Unblock-File .\deploy.ps1`
5. If `MachinePolicy` or `UserPolicy` in step 1 has a value, your company set it. Ask
   your administrator.
