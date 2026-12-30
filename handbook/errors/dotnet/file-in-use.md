---
title: Another program still has this file open
match: 'The process cannot access the file ''[^'']+'' because it is being used by another process'
example: 'System.IO.IOException: The process cannot access the file ''C:\shop\data.txt'' because it is being used by another process.'
links:
  - https://learn.microsoft.com/en-us/dotnet/csharp/language-reference/statements/using
  - https://learn.microsoft.com/en-us/dotnet/api/system.io.fileshare
---

## Cause
Somebody has this file open, and Windows lets nobody else in. Very often, "another
process" is your own program, which didn't close the file.

## Fix
1. Put `using` in front of everything that opens a file. It then closes by itself:
   ```csharp
   using (var writer = new StreamWriter("data.txt"))
   {
       writer.WriteLine("Hello");
   }
   ```
2. `File.Create("data.txt")` also leaves the file open. If you write to it right after,
   you don't need this line. `File.WriteAllText()` makes the file by itself.
3. If it's a `.dll` or `.exe` while building, your program is still running. Stop it, and
   build again. Look in the Task Manager if you don't see it.
4. If it's really another program, close it. This can be Excel, a virus scanner or
   OneDrive. The Resource Monitor of Windows finds it: "CPU", then "Associated Handles".
5. To read a log that another program is writing, allow the writing:
   `new FileStream(path, FileMode.Open, FileAccess.Read, FileShare.ReadWrite)`
6. On a website, two visitors may write at the same time. Use a database for this.
