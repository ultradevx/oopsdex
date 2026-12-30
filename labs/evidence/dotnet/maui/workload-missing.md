# .NET needs an extra part to build this app

Tested on 2026-12-30 with .NET SDK 11.0.101.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# A library for Android, as an app with .NET MAUI has it
rm Program.cs
write shop.csproj <<'E'
<Project Sdk="Microsoft.NET.Sdk">
  <PropertyGroup>
    <TargetFramework>net{VERSION}-android</TargetFramework>
  </PropertyGroup>
</Project>
E
sed -i "s/{VERSION}/$(dotnet --version | cut -d. -f1).0/" shop.csproj
write Shop.cs <<'E'
public class Shop : Android.App.Activity { }
E
````

## 2. Run the app
````sh
dotnet build
````

It fails with the real error:
````text
  Determining projects to restore...
/usr/share/dotnet/sdk/11.0.101/Sdks/Microsoft.NET.Sdk/targets/Microsoft.NET.Sdk.ImportWorkloads.targets(38,5): error NETSDK1147: To build this project, the following workloads must be installed: android [/app/shop.csproj
/usr/share/dotnet/sdk/11.0.101/Sdks/Microsoft.NET.Sdk/targets/Microsoft.NET.Sdk.ImportWorkloads.targets(38,5): error NETSDK1147: To install these workloads, run the following command: dotnet workload restore [/app/shop.c
Build FAILED.
/usr/share/dotnet/sdk/11.0.101/Sdks/Microsoft.NET.Sdk/targets/Microsoft.NET.Sdk.ImportWorkloads.targets(38,5): error NETSDK1147: To build this project, the following workloads must be installed: android [/app/shop.csproj
/usr/share/dotnet/sdk/11.0.101/Sdks/Microsoft.NET.Sdk/targets/Microsoft.NET.Sdk.ImportWorkloads.targets(38,5): error NETSDK1147: To install these workloads, run the following command: dotnet workload restore [/app/shop.c
    0 Warning(s)
    1 Error(s)
Time Elapsed 00:00:00.47
````

## 3. What Oopsdex says
````text
❌ .NET needs an extra part to build this app
   NETSDK1147: To build this project, the following workloads must be installed: android [/app/shop.csproj]
````

## 4. Step 1 of the fix

> 1. Go to the folder of the project. This installs everything that it needs:
>    `dotnet workload restore`

````sh
dotnet workload restore
````

Ran with .NET SDK 11.0.101.
The error is gone:
````text
  Determining projects to restore...
  Restored /app/shop.csproj (in 80 ms).
  shop -> /app/bin/Debug/net11.0-android/shop.dll
Build succeeded.
    0 Warning(s)
    0 Error(s)
Time Elapsed 00:00:05.66
````
