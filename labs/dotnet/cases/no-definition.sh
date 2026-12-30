entry=dotnet/no-definition

cause() {
  write Program.cs <<'E'
  var product = "Tea";
  Console.WriteLine($"{product} has {product.Lenght} letters");
E
}

try() {
  dotnet run
}

fix_1() {
  sed -i 's/Lenght/Length/' Program.cs
}
