entry=php/laravel/route-not-defined

cause() {
  # Only members may open this page. The others go to a route called "login".
  write routes/web.php <<'E'
  <?php
  use Illuminate\Support\Facades\Route;

  Route::get('/orders', fn () => 'Your orders')->middleware('auth');
  Route::get('/login', fn () => 'Login page');
E
  echo 'User-Agent: shop-app' > headers.txt
}

try() {
  # We aren't logged in, so the right answer is the login page, or 401 for an app.
  rm -f storage/logs/laravel.log
  start_laravel
  page /orders -H @headers.txt -L -o page.html -w '%{http_code} %{url_effective}\n' | tee answer.txt
  if ! grep -qE '^200 .*/login$|^401 ' answer.txt; then head -5 storage/logs/laravel.log; return 1; fi
}

fix_2() {
  sed -i "s/'Login page');/'Login page')->name('login');/" routes/web.php
}

fix_3() {
  echo 'Accept: application/json' >> headers.txt
}
