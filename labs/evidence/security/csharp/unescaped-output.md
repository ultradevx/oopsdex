# An ASP.NET page prints a variable as HTML without escaping it (XSS)

Tested on 2026-12-29 with .NET SDK 11.0.101, Microsoft.Data.Sqlite 11.0.1.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
write Program.cs <<'E'
var builder = WebApplication.CreateBuilder(args);
builder.Services.AddRazorPages();
var app = builder.Build();
app.MapRazorPages();
app.Run();
E
write Pages/Search.cshtml <<'E'
@page
@{ var q = Request.Query["q"].ToString(); }
<p>You searched for: @Html.Raw(q)</p>
E
````

## 2. Attack it
````sh
start_shop
page '/search?q=<script>steal()</script>' --globoff | shows '<script>steal()</script>'
````

The attack works:
````text
Build succeeded.
    0 Warning(s)
    0 Error(s)
Time Elapsed 00:00:01.14
<p>You searched for: <script>steal()</script></p>
````

## 3. What Oopsdex finds
````text
Pages/Search.cshtml:3
  <p>You searched for: @Html.Raw(q)</p>
````

## 4. The safe code
````sh
sed -i 's/@Html.Raw(q)/@q/' Pages/Search.cshtml
````

## 5. Attack it again
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
Build succeeded.
    0 Warning(s)
    0 Error(s)
Time Elapsed 00:00:01.15
<p>You searched for: &lt;script&gt;steal()&lt;/script&gt;</p>
````
