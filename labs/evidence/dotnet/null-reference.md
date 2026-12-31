# .NET code uses an object that is null

Tested on 2026-12-30 with .NET SDK 11.0.101.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write Program.cs <<'E'
List<User> users = [new("Ana", new("Lisbon"))];
var user = users.FirstOrDefault(u => u.Name == "Ben");
var city = user.Address.City;
Console.WriteLine($"Ben lives in: {city}");

record User(string Name, Address Address);
record Address(string City);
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
/app/Program.cs(3,12): warning CS8602: Dereference of a possibly null reference. [/app/shop.csproj]
Unhandled exception. System.NullReferenceException: Object reference not set to an instance of an object.
   at Program.<Main>$(String[] args) in /app/Program.cs:line 3
````

## 3. What Oopsdex says
````text
❌ .NET code uses an object that is null
   System.NullReferenceException: Object reference not set to an instance of an object.
````

## 4. Step 2 of the fix

> 2. Find out why it is null, and give it a value there. This is the real fix.

````sh
# The program forgot this user.
sed -i 's/new("Ana", new("Lisbon"))/&, new("Ben", new("Porto"))/' Program.cs
````

Ran with .NET SDK 11.0.101.
The error is gone:
````text
Using launch settings from /app/Properties/launchSettings.json...
Building...
/app/Program.cs(3,12): warning CS8602: Dereference of a possibly null reference. [/app/shop.csproj]
Ben lives in: Porto
````

## 5. Step 3 of the fix

> 3. If null is normal here, say what should happen then:
>    `var city = user?.Address?.City ?? "unknown";`

````sh
sed -i 's/user.Address.City/user?.Address?.City ?? "unknown"/' Program.cs
````

Ran with .NET SDK 11.0.101.
The error is gone:
````text
Using launch settings from /app/Properties/launchSettings.json...
Building...
Ben lives in: unknown
````
