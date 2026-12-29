entry=dotnet/null-reference

cause() {
  write Program.cs <<'E'
  List<User> users = [new("Ana", new("Lisbon"))];
  var user = users.FirstOrDefault(u => u.Name == "Ben");
  var city = user.Address.City;
  Console.WriteLine($"Ben lives in: {city}");

  record User(string Name, Address Address);
  record Address(string City);
E
}

try() {
  dotnet run
}

fix() {
  sed -i 's/user.Address.City/user?.Address?.City ?? "unknown"/' Program.cs
}
