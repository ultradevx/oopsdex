---
title: Entity Framework couldn't save your changes
match: 'DbUpdateException: An error occurred while (?:saving the entity changes|updating the entries)'
example:
  - 'Microsoft.EntityFrameworkCore.DbUpdateException: An error occurred while saving the entity changes. See the inner exception for details.'
  - 'Microsoft.EntityFrameworkCore.DbUpdateException: An error occurred while updating the entries. See the inner exception for details.'
links:
  - https://learn.microsoft.com/en-us/ef/core/saving/
  - https://learn.microsoft.com/en-us/dotnet/api/microsoft.entityframeworkcore.dbupdateexception
---

## Cause
The database said no to `SaveChanges()`. This message doesn't say why. The real reason is
in the inner exception.

## Fix
1. Find the line that starts with `--->`. It is just below the message. If your log
   doesn't show it, print the whole error, not only `ex.Message`:
   `Console.WriteLine(ex);`
2. Then fix what it says:
   - `UNIQUE constraint failed` or `duplicate key`: this value is already there. Look for
     it first, and tell the user, for example that the email address is taken.
   - `FOREIGN KEY constraint`: the row points to another row that doesn't exist. Save that
     one first, or check the id.
   - `NOT NULL constraint` or `Cannot insert the value NULL`: a value is missing. Set it.
   - `no such table` or `Invalid object name`: the tables are old. Run
     `dotnet ef database update`
3. If a wrong object stays in the same `DbContext`, the next `SaveChanges()` fails too.
   Use a new `DbContext` for each request.

Don't catch the error and go on as if nothing happened. Nothing from this `SaveChanges()`
was saved.
