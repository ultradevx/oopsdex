# C# doesn't check who it is talking to

Tested on 2026-12-30 with .NET SDK 11.0.101.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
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
````

## 2. Attack it
````sh
# Somebody else answers instead of the bank, with a certificate that they signed themselves.
serve dotnet bank/out/bank.dll impostor
pay || true
page / | shows our-password
````

The attack works:
````text
Using launch settings from /app/Properties/launchSettings.json...
Building...
Hello from the impostor
The impostor received: our-password
````

## 3. What Oopsdex finds
````text
Program.cs:2
  handler.ServerCertificateCustomValidationCallback = (message, cert, chain, errors) => true;
````

## 4. Steps 1 and 3 of the fix

> 1. Remove the setting. If the certificate is out of date, renew it.

> 3. If the other server uses your company's own certificate, add that certificate to the
>    trusted ones of the system. Then the normal check works.

````sh
# The normal check. The company's own certificate is one that this computer trusts.
sed -i '/ServerCertificateCustomValidationCallback/d' Program.cs
mkdir trusted
cp company-ca.pem trusted
openssl rehash trusted
````

Ran with .NET SDK 11.0.101.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
Using launch settings from /app/Properties/launchSettings.json...
Building...
Unhandled exception. System.Net.Http.HttpRequestException: The SSL connection could not be established, see inner exception.
 ---> System.Security.Authentication.AuthenticationException: Authentication failed, see inner exception.
 ---> System.Security.Authentication.AuthenticationException: The remote certificate is invalid because of errors in the certificate chain: UntrustedRoot
   at Interop.OpenSsl.CertVerifyCallback(IntPtr storeCtx, IntPtr arg)
… (33 more lines) …
   at System.Net.Http.HttpMessageHandlerStage.SendAsync(HttpRequestMessage request, CancellationToken cancellationToken)
   at System.Net.Http.SocketsHttpHandler.<SendAsync>g__CreateHandlerAndSendAsync|122_0(HttpRequestMessage request, CancellationToken cancellationToken)
   at System.Net.Http.HttpClient.GetStringAsyncCore(HttpRequestMessage request, CancellationToken cancellationToken)
   at Program.<Main>$(String[] args) in /app/Program.cs:line 5
   at Program.<Main>(String[] args)
The impostor received: nothing
````
