entry=dotnet/maui/workload-missing

cause() {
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
}

try() {
  dotnet build
}

fix_1() {
  dotnet workload restore
}
