entry=dotnet/type-not-found

cause() {
  write Program.cs <<'E'
  using Newtonsoft.Json;

  Console.WriteLine(JsonConvert.SerializeObject(new { product = "Tea" }));
E
}

try() {
  dotnet run
}

fix_1() {
  dotnet add package Newtonsoft.Json
}
