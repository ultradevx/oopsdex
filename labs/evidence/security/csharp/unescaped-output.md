# An ASP.NET page prints a variable as HTML without escaping it (XSS)

Tested on 2026-12-30 with .NET SDK 11.0.101.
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
Time Elapsed 00:00:01.39
<p>You searched for: <script>steal()</script></p>
````

## 3. What Oopsdex finds
````text
Pages/Search.cshtml:3
  <p>You searched for: @Html.Raw(q)</p>
````

## 4. Step 1 of the fix

> 1. Print it as text: `@Model.Comment`, or `@comment` in Blazor. ASP.NET escapes it for
>    you.

````sh
sed -i 's/@Html.Raw(q)/@q/' Pages/Search.cshtml
````

Ran with .NET SDK 11.0.101.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
Build succeeded.
    0 Warning(s)
    0 Error(s)
Time Elapsed 00:00:01.39
<p>You searched for: &lt;script&gt;steal()&lt;/script&gt;</p>
````

## 5. Step 2 of the fix

> 2. If it must be HTML, clean it first, for example with the `HtmlSanitizer` package:
>    ```cshtml
>    @{ var sanitizer = new Ganss.Xss.HtmlSanitizer(); }
>    <p>@Html.Raw(sanitizer.Sanitize(Model.Comment))</p>
>    ```
>    In Blazor, it's `(MarkupString)sanitizer.Sanitize(comment)`.

````sh
dotnet add package HtmlSanitizer
sed -i 's/@Html.Raw(q)/@Html.Raw(sanitizer.Sanitize(q))/
  s/^@{ var q = .*/&\n@{ var sanitizer = new Ganss.Xss.HtmlSanitizer(); }/' Pages/Search.cshtml
````

Ran with .NET SDK 11.0.101, HtmlSanitizer 11.0.113.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
Build succeeded.
    0 Warning(s)
    0 Error(s)
Time Elapsed 00:00:01.39
<p>You searched for: </p>
````
