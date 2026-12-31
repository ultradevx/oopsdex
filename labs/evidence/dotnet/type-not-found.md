# C# doesn't know this type or namespace

Tested on 2026-12-30 with .NET SDK 11.0.101, Newtonsoft.Json 13.0.4.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write Program.cs <<'E'
using Newtonsoft.Json;

Console.WriteLine(JsonConvert.SerializeObject(new { product = "Tea" }));
E
````

## 2. Run the app
````sh
dotnet run
````

It fails with the real error:
````text
Using launch settings from /app/Properties/launchSettings.json...
Building...
/app/Program.cs(1,7): error CS0246: The type or namespace name 'Newtonsoft' could not be found (are you missing a using directive or an assembly reference?) [/app/shop.csproj]
The build failed. Fix the build errors and run again.
````

## 3. What Oopsdex says
````text
❌ C# doesn't know this type or namespace
   error CS0246: The type or namespace name 'Newtonsoft' could not be found (are you missing a using directive or an assembly reference?) [/app/shop.csproj]
````

## 4. Step 1 of the fix

> 1. If the name is from a package, add the package in the folder of the project:
>    `dotnet add package Newtonsoft.Json`
>    Look for the right name on nuget.org. It can be longer than the one in the code.

````sh
dotnet add package Newtonsoft.Json
````

Ran with .NET SDK 11.0.101, Newtonsoft.Json 13.0.4.
The error is gone:
````text
Using launch settings from /app/Properties/launchSettings.json...
Building...
{"product":"Tea"}
````
