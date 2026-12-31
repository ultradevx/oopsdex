// Oopsdex example: C# doesn't check who it is talking to
//
// Open this file in VS Code with the Oopsdex extension. The
// ServerCertificateCustomValidationCallback line below is underlined. Move the
// mouse over it to read why: anyone on the network can pretend to be the server.
// With "Fix it" (Ctrl+. or Cmd+. on a Mac), Oopsdex sets the callback to null, so .NET checks again.

using System;
using System.Net.Http;
using System.Threading.Tasks;

public static class StatusClient
{
    public static async Task Main()
    {
        var handler = new HttpClientHandler();
        handler.ServerCertificateCustomValidationCallback = (message, cert, chain, errors) => true;

        using var client = new HttpClient(handler);
        var status = await client.GetStringAsync("https://api.example.com/status");
        Console.WriteLine(status);
    }
}
