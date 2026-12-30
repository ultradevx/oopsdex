---
title: An F# match forgets a case
match:
  - 'FS0025: Incomplete pattern matches on this expression'
  - 'MatchFailureException: The match cases were incomplete'
example:
  - 'Program.fs(4,11): warning FS0025: Incomplete pattern matches on this expression. For example, the value ''Cancelled'' may indicate a case not covered by the pattern(s).'
  - 'Microsoft.FSharp.Core.MatchFailureException: The match cases were incomplete'
links:
  - https://learn.microsoft.com/en-us/dotnet/fsharp/language-reference/compiler-messages/fs0025
  - https://learn.microsoft.com/en-us/dotnet/fsharp/language-reference/pattern-matching
---

## Cause
A `match` has no line for some values. This is only a warning, so the program starts. But
it crashes with a `MatchFailureException` as soon as it gets such a value.

## Fix
1. The message often has an example of what is missing. Add a line for it:
   ```fsharp
   match status with
   | Paid -> "paid"
   | Open -> "open"
   | Cancelled -> "cancelled"
   ```
   For a list, it's often the empty one: `| [] -> None`
2. If each line has a `when`, F# can't know that they cover everything. Write the last one
   without it: `| _ -> "not plus"`
3. For your own types, don't use `| _ ->`. If you add a new case later, F# can't warn you
   any more.
4. To never miss this warning, make it an error, in a `PropertyGroup` of the `.fsproj`:
   `<WarningsAsErrors>FS0025</WarningsAsErrors>`
