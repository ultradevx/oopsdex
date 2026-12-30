---
title: .NET doesn't know how to make this service
match: 'Unable to resolve service for type ''[^'']+'' while attempting to activate'
example: 'System.InvalidOperationException: Unable to resolve service for type ''Shop.IEmailSender'' while attempting to activate ''Shop.AccountController''.'
links:
  - https://learn.microsoft.com/en-us/aspnet/core/fundamentals/dependency-injection
  - https://learn.microsoft.com/en-us/dotnet/core/extensions/dependency-injection
---

## Cause
The class at the end of the message wants the first type in its constructor. But nobody
told .NET how to make one.

## Fix
1. Add it in `Program.cs`, before the line with `builder.Build()`:
   `builder.Services.AddScoped<IEmailSender, EmailSender>();`
   First what the class asks for, then the class that does the work.
2. If you already have `AddScoped<EmailSender>()`, that isn't enough. .NET then only knows
   `EmailSender`, not `IEmailSender`. Or the constructor asks for the class, but you added
   the interface. Both must be the same.
3. For a `DbContext`, it's another line:
   `builder.Services.AddDbContext<ShopContext>(...);`
4. For `HttpClient`, it's `builder.Services.AddHttpClient();`
5. If the type is from a library, its docs name the line. It mostly starts with `Add`.
6. If the type is `string` or `int`, .NET can't guess the value. Take it from
   `IConfiguration` in the constructor.

Not sure between the three? `AddScoped` makes one for each request, and fits mostly.
`AddSingleton` makes one for everybody. Never put a `DbContext` in there.
