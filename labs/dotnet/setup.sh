# A small web app with the newest .NET, exactly as "dotnet new web" makes it, and SQLite.
#
# Every entry in handbook/errors/dotnet has a case. dotnet/maui/workload-missing uses the
# workload for Android, because the one for iOS needs a Mac.
export DOTNET_CLI_TELEMETRY_OPTOUT=1 DOTNET_NOLOGO=1 DOTNET_CLI_UI_LANGUAGE=en
# A server for the build would keep running after its case.
export MSBUILDDISABLENODEREUSE=1 UseSharedCompilation=false

setup() {
  dotnet new web --name shop --output .
  dotnet add package Microsoft.Data.Sqlite
  # Build it once. The cases are much faster then.
  dotnet build
}

versions() {
  dotnet --version | sed 's/^/.NET SDK /'
  sed -n 's/.*<PackageReference Include="\([^"]*\)" Version="\([^"]*\)".*/\1 \2/p' shop.csproj
}

# start_shop builds the web app and starts it.
start_shop() {
  dotnet build --verbosity quiet
  serve dotnet bin/Debug/net*/shop.dll --urls "http://127.0.0.1:$PORT"
}
