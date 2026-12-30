entry=security/php/redirect-from-request

unsafe() {
  # Only members may open /orders. The others go to the login first, and then back.
  write routes/web.php <<'E'
  <?php
  Route::get('/orders', fn () => 'Your orders')->middleware('auth');
  Route::get('/login', function () {
      Auth::login(App\Models\User::first());
      return redirect(request('next'));
  })->name('login');
E
  sed -i "s#^ *->withMiddleware(function .*#&\n        \$middleware->redirectGuestsTo('/login?next=/orders');#" bootstrap/app.php
  php artisan db:seed --force
}

works() {
  start_laravel
  page /orders -L -c cookies.txt | shows 'Your orders'
}

attack() {
  start_laravel
  page '/login?next=https://evil.example/login' -o page.html -w '%{redirect_url}' | shows evil.example
}

safe_1() {
  sed -i "s#return redirect(.*#return redirect()->intended('/dashboard');#" routes/web.php
}

safe_2() {
  # Only the pages that we know.
  sed -i "s#return redirect(.*#\$pages = ['/orders' => '/orders', '/profile' => '/profile'];\n      return redirect(\$pages[request('next')] ?? '/');#" routes/web.php
}
