---
title: F# doesn't know this name
match: 'FS0039: The .+ (?:is not defined|does not define )'
example:
  - 'Program.fs(2,14): error FS0039: The value or constructor ''prise'' is not defined. Maybe you want one of the following:'
  - 'Cart.fs(3,6): error FS0039: The namespace or module ''Prices'' is not defined.'
  - 'Program.fs(1,20): error FS0039: The type ''String'' does not define the field, constructor or member ''Lenght''.'
links: https://learn.microsoft.com/en-us/dotnet/fsharp/language-reference/import-declarations-the-open-keyword
---

## Cause
Your code uses the name in the message, but F# hasn't seen it before this place. F# reads
a file from top to bottom, and the files in the order of the `.fsproj`.

## Fix
1. Check the spelling. `price` and `Price` are two different names. The lines below the
   error often have the right one.
2. If your own function is further down in the file, move it above this line.
3. If it's in another file, this file must come first in the `.fsproj`. `Program.fs` is
   always the last one:
   ```xml
   <ItemGroup>
     <Compile Include="Prices.fs" />
     <Compile Include="Program.fs" />
   </ItemGroup>
   ```
4. If it's from .NET or from another module, write `open` at the top. For `Math.Round`,
   it's `open System`. For your own `module Prices`, it's `open Prices`.
5. If it's from a package, add the package: `dotnet add package Name`
