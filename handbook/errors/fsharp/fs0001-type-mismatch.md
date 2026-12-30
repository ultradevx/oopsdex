---
title: F# wants another type here
match: 'FS0001: (?:This expression was expected to have type|The type .+ (?:does not match|is not compatible with) the type|Type mismatch\. |All (?:branches|elements) of |This .if. expression is missing|The .if. expression needs to have type|A pattern match guard must be)'
example:
  - 'Program.fs(2,14): error FS0001: This expression was expected to have type'
  - 'Program.fs(3,23): error FS0001: The type ''int'' does not match the type ''float'''
  - 'Program.fs(2,19): error FS0001: This ''if'' expression is missing an ''else'' branch.'
links:
  - https://learn.microsoft.com/en-us/dotnet/fsharp/language-reference/compiler-messages/fs0001
  - https://learn.microsoft.com/en-us/dotnet/fsharp/language-reference/casting-and-conversions
---

## Cause
The value has another type than this place needs. The message has both. F# doesn't change
numbers and texts by itself in a calculation, not even from `int` to `float`.

## Fix
1. Convert the value:
   - Number to number: `price * float count`
   - Number to text: `"Total: " + string n`, or shorter: `$"Total: {n}"`
   - Text to number: `int text`. This crashes if the text isn't a number. For text from
     people or files, use this:
     ```fsharp
     match System.Int32.TryParse text with
     | true, n -> printfn "%d" n
     | _ -> printfn "not a number"
     ```
2. If it says `int option`, the value can be missing. Say what to use then:
   `find 1 |> Option.defaultValue 0`
3. If it says `int -> int`, you have a function and not its result. It needs one more
   argument.
4. If it's about an `if`, both parts must have the same type, and `else` must be there:
   `if n > 5 then "big" else "small"`
