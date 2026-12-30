---
title: C# doesn't know this name here
match: 'error CS0103: '
example: 'Program.cs(18,9): error CS0103: The name ''total'' does not exist in the current context'
links:
  - https://learn.microsoft.com/en-us/dotnet/csharp/language-reference/compiler-messages/cs0103
  - https://learn.microsoft.com/en-us/dotnet/csharp/language-reference/keywords/using-directive
---

## Cause
Your code uses the name in the message, but at this place there is nothing with this name.
The numbers after the file name are the line and the column.

## Fix
1. Check the spelling. `Total` and `total` are two different names.
2. A variable that was made inside `{ }` only exists there. Make it before the `{`:
   ```csharp
   int total = 0;
   foreach (var item in items)
   {
       total += item.Price;
   }
   Console.WriteLine(total);
   ```
   The same is true for a variable made inside `try`. `catch` doesn't know it.
3. If it's a class, like `File` or `JsonSerializer`, the line with `using` is missing at
   the top. In Visual Studio, click on the name and press Ctrl+. (the dot).
4. If it's `InitializeComponent`, the names in the `.xaml` and the `.cs` file don't fit.
   Compare `x:Class` with the namespace and the class.
5. If it's in another class, write its name in front: `Prices.Total`
