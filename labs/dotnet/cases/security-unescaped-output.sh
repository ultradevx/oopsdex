entry=security/csharp/unescaped-output

unsafe() {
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
}

works() {
  start_shop
  page '/search?q=shoes' | shows 'You searched for: shoes'
}

attack() {
  start_shop
  page '/search?q=<script>steal()</script>' --globoff | shows '<script>steal()</script>'
}

safe_1() {
  sed -i 's/@Html.Raw(q)/@q/' Pages/Search.cshtml
}

safe_2() {
  dotnet add package HtmlSanitizer
  sed -i 's/@Html.Raw(q)/@Html.Raw(sanitizer.Sanitize(q))/
    s/^@{ var q = .*/&\n@{ var sanitizer = new Ganss.Xss.HtmlSanitizer(); }/' Pages/Search.cshtml
}
