entry=security/csharp/tls-check-off

unsafe() {
  add_bank
  # This program sends our password to the bank.
  write Program.cs <<'E'
  var handler = new HttpClientHandler();
  handler.ServerCertificateCustomValidationCallback = (message, cert, chain, errors) => true;
  var client = new HttpClient(handler);
  client.DefaultRequestHeaders.Add("Authorization", "our-password");
  var port = int.Parse(Environment.GetEnvironmentVariable("PORT")!) + 1;
  Console.WriteLine(await client.GetStringAsync($"https://localhost:{port}/"));
E
}

works() {
  serve dotnet bank/out/bank.dll bank
  pay | shows 'Hello from the bank'
}

attack() {
  # Somebody else answers instead of the bank, with a certificate that they signed themselves.
  serve dotnet bank/out/bank.dll impostor
  pay || true
  page / | shows our-password
}

safe_1_3() {
  # The normal check. The company's own certificate is one that this computer trusts.
  sed -i '/ServerCertificateCustomValidationCallback/d' Program.cs
  mkdir trusted
  cp company-ca.pem trusted
  openssl rehash trusted
}

# pay starts the program. Linux looks in this folder for the certificates that it trusts.
pay() { SSL_CERT_DIR=$PWD/trusted dotnet run; }

# add_bank makes certificates, and a program that is the bank or an impostor. Its page on $PORT
# shows what it received.
add_bank() {
  # The company's own certificate, and one for the bank that the company signed.
  openssl req -x509 -newkey rsa:2048 -nodes -subj '/CN=Our company' -keyout company-ca.key -out company-ca.pem
  openssl req -x509 -newkey rsa:2048 -nodes -subj '/CN=localhost' -addext 'subjectAltName=DNS:localhost' \
    -addext 'basicConstraints=critical,CA:FALSE' -CA company-ca.pem -CAkey company-ca.key -keyout bank.key -out bank.pem
  openssl req -x509 -newkey rsa:2048 -nodes -subj '/CN=localhost' -addext 'subjectAltName=DNS:localhost' \
    -keyout impostor.key -out impostor.pem
  dotnet new web --name bank --output bank
  write bank/Program.cs <<'E'
  using System.Security.Cryptography.X509Certificates;

  var name = args[0];
  var port = int.Parse(Environment.GetEnvironmentVariable("PORT")!);
  var received = "nothing";
  var builder = WebApplication.CreateBuilder();
  builder.WebHost.ConfigureKestrel(server =>
  {
      server.ListenLocalhost(port);
      server.ListenLocalhost(port + 1, page => page.UseHttps(X509Certificate2.CreateFromPemFile($"{name}.pem", $"{name}.key")));
  });
  var app = builder.Build();
  app.MapGet("/", (HttpRequest request) =>
  {
      if (!request.IsHttps) return $"The {name} received: {received}";
      received = request.Headers.Authorization.ToString();
      return $"Hello from the {name}";
  });
  app.Run();
E
  dotnet build bank --output bank/out
  # The program of the shop must not contain the code of the bank.
  sed -i 's#<Nullable>#<DefaultItemExcludes>$(DefaultItemExcludes);bank/**</DefaultItemExcludes>\n    <Nullable>#' shop.csproj
}
