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

fix_2() {
  # The program forgot this user.
  sed -i 's/new("Ana", new("Lisbon"))/&, new("Ben", new("Porto"))/' Program.cs
}

fix_3() {
  sed -i 's/user.Address.City/user?.Address?.City ?? "unknown"/' Program.cs
}
