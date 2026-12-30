# This C# type doesn't have a method or value with this name

Tested on 2026-12-30 with .NET SDK 11.0.101.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write Program.cs <<'E'
var product = "Tea";
Console.WriteLine($"{product} has {product.Lenght} letters");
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
/app/Program.cs(2,44): error CS1061: 'string' does not contain a definition for 'Lenght' and no accessible extension method 'Lenght' accepting a first argument of type 'string' could be found (are you missing a using dir
The build failed. Fix the build errors and run again.
````

## 3. What Oopsdex says
````text
❌ This C# type doesn't have a method or value with this name
   error CS1061: 'string' does not contain a definition for 'Lenght' and no accessible extension method 'Lenght' accepting a first argument of type 'string' could …
````

## 4. Step 1 of the fix

> 1. Look for a typo: `Lenght` is `Length`. Upper and lower case counts too.

````sh
sed -i 's/Lenght/Length/' Program.cs
````

Ran with .NET SDK 11.0.101.
The error is gone:
````text
Using launch settings from /app/Properties/launchSettings.json...
Building...
Tea has 3 letters
````
